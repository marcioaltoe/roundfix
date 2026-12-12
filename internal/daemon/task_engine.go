package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"roundfix/internal/agent"
	"roundfix/internal/app"
	"roundfix/internal/lighttier"
	"roundfix/internal/preflight"
	"roundfix/internal/rounds"
	"roundfix/internal/runevent"
	"roundfix/internal/secretscan"
	"roundfix/internal/spec"
	"roundfix/internal/speccheck"
	"roundfix/internal/store"
	runworktree "roundfix/internal/worktree"
)

// QAMechanicalStage is the Daemon-owned, verdict-free pass that runs before
// the QA Agent Session. Its implementation reads repository facts only.
type QAMechanicalStage interface {
	Run(context.Context, speccheck.MechanicalRequest) (speccheck.MechanicalResult, error)
}

// SpecCheckQAMechanicalStage connects the Daemon to the repository's
// citation-only mechanical detectors.
type SpecCheckQAMechanicalStage struct{}

var _ QAMechanicalStage = SpecCheckQAMechanicalStage{}

func (SpecCheckQAMechanicalStage) Run(ctx context.Context, request speccheck.MechanicalRequest) (speccheck.MechanicalResult, error) {
	return speccheck.RunMechanicalStage(ctx, request)
}

type verificationMode uint8

const (
	verificationShared verificationMode = iota
	verificationExclusive
)

func (mode verificationMode) String() string {
	switch mode {
	case verificationExclusive:
		return "exclusive"
	default:
		return "shared"
	}
}

// verificationGate hands out Verification Capacity. TryAcquire never
// blocks: it reports whether the attempt owns capacity right away, which is
// what tells a caller that the attempt is about to queue and must start
// honoring Stop Requests for work it has not begun (Core Feature 9).
type verificationGate interface {
	Acquire(context.Context, verificationMode) (release func(), err error)
	TryAcquire(verificationMode) (release func(), acquired bool)
}

type fairVerificationGate struct {
	mu               sync.Mutex
	capacity         int
	activeShared     int
	exclusiveActive  bool
	exclusiveWaiters int
	changed          chan struct{}
}

func newVerificationGate(capacity int) verificationGate {
	return &fairVerificationGate{
		capacity: capacity,
		changed:  make(chan struct{}),
	}
}

func (gate *fairVerificationGate) Acquire(ctx context.Context, mode verificationMode) (func(), error) {
	gate.mu.Lock()
	if err := ctx.Err(); err != nil {
		gate.mu.Unlock()
		return nil, err
	}

	switch mode {
	case verificationShared:
		return gate.acquireShared(ctx)
	case verificationExclusive:
		gate.exclusiveWaiters++
		return gate.acquireExclusive(ctx)
	default:
		gate.mu.Unlock()
		return nil, fmt.Errorf("acquire Verification Capacity: unknown mode %d", mode)
	}
}

// TryAcquire grants capacity only when it is free right now and no
// exclusive retry is already queued. It never registers a waiter, so a
// failed try leaves gate state and fairness exactly as it found them.
func (gate *fairVerificationGate) TryAcquire(mode verificationMode) (func(), bool) {
	gate.mu.Lock()
	defer gate.mu.Unlock()
	if gate.exclusiveWaiters > 0 || !gate.grantableLocked(mode) {
		return nil, false
	}
	gate.grantLocked(mode)
	return gate.release(mode), true
}

func (gate *fairVerificationGate) acquireShared(ctx context.Context) (func(), error) {
	for {
		if err := ctx.Err(); err != nil {
			gate.mu.Unlock()
			return nil, err
		}
		if gate.grantableLocked(verificationShared) {
			gate.grantLocked(verificationShared)
			gate.mu.Unlock()
			return gate.release(verificationShared), nil
		}
		changed := gate.changed
		gate.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-changed:
		}
		gate.mu.Lock()
	}
}

func (gate *fairVerificationGate) acquireExclusive(ctx context.Context) (func(), error) {
	for {
		if err := ctx.Err(); err != nil {
			gate.exclusiveWaiters--
			gate.notifyLocked()
			gate.mu.Unlock()
			return nil, err
		}
		if gate.grantableLocked(verificationExclusive) {
			gate.exclusiveWaiters--
			gate.grantLocked(verificationExclusive)
			gate.mu.Unlock()
			return gate.release(verificationExclusive), nil
		}
		changed := gate.changed
		gate.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-changed:
		}
		gate.mu.Lock()
	}
}

// grantableLocked reports whether mode can take capacity immediately. A
// shared attempt also waits behind any queued exclusive retry so the retry
// cannot starve; an exclusive attempt waits until every attempt drained.
func (gate *fairVerificationGate) grantableLocked(mode verificationMode) bool {
	switch mode {
	case verificationShared:
		return !gate.exclusiveActive && gate.exclusiveWaiters == 0 && gate.activeShared < gate.capacity
	case verificationExclusive:
		return !gate.exclusiveActive && gate.activeShared == 0
	default:
		return false
	}
}

func (gate *fairVerificationGate) grantLocked(mode verificationMode) {
	switch mode {
	case verificationShared:
		gate.activeShared++
	case verificationExclusive:
		gate.exclusiveActive = true
	}
}

func (gate *fairVerificationGate) release(mode verificationMode) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			gate.mu.Lock()
			switch mode {
			case verificationShared:
				if gate.activeShared > 0 {
					gate.activeShared--
				}
			case verificationExclusive:
				gate.exclusiveActive = false
			}
			gate.notifyLocked()
			gate.mu.Unlock()
		})
	}
}

func (gate *fairVerificationGate) notifyLocked() {
	close(gate.changed)
	gate.changed = make(chan struct{})
}

// TaskPlan is the validated input for one Task cycle over an
// already-created implement Run: the full Task Graph in the deterministic
// topological order spec.Load produced. WorkDir is the git root and the
// Agent working directory. RunWorktree is this Run's own checkout, whose
// Branch is the Run Branch and never the branch the Spec's work lands on;
// TargetBranch is that branch — the Spec's target branch as recorded on
// the Run — and stays empty for a Run that recorded none.
type TaskPlan struct {
	LightTier                          lighttier.Plan
	RunID                              string
	Session                            agent.SessionRef
	WorkDir                            string
	RunWorktree                        runworktree.Ref
	TargetBranch                       string
	HeadSHA                            string
	Authorization                      spec.AuthorizationResolution
	SpecsRoot                          string
	ArtifactDir                        string
	AgentLogs                          bool
	Spec                               spec.Spec
	Tasks                              []spec.Task
	Runtime                            agent.RuntimeSpec
	AgentSelections                    AgentSelectionProfiles
	RuntimeFactory                     AgentRuntimeFactory
	Concurrency                        int
	VerificationConcurrency            int
	RepositoryVerification             string
	FormatCommand                      string
	RepositoryVerificationAtSettlement bool
	verificationRerun                  bool
	settlementChecks                   bool
	specConsistencyBaseline            map[string]struct{}
	RunStartedAt                       time.Time
	BudgetEnabled                      bool
	MaxRunDuration                     time.Duration
	verificationGate                   verificationGate
	runBudget                          *taskCycleBudget
	CopyList                           []string
	Bootstrap                          runworktree.BootstrapSpec
	BootstrapOutput                    io.Writer
}

// VerificationProbe records how one Task's Verification commands behave
// against the unchanged tree before the Agent Session owner exists.
type VerificationProbe struct {
	TaskID   string
	Commands []CommandVerdict
}

type preWorkProbeCommandPayload struct {
	Command      string `json:"command"`
	Verdict      string `json:"verdict"`
	ProbeLogPath string `json:"probe_log_path"`
}

func (probe VerificationProbe) Vacuous() []string {
	commands := make([]string, 0, len(probe.Commands))
	for _, result := range probe.Commands {
		if result.Vacuous {
			commands = append(commands, result.Command)
		}
	}
	return commands
}

func (probe VerificationProbe) Unknown() []string {
	commands := make([]string, 0, len(probe.Commands))
	for _, result := range probe.Commands {
		if result.Unknown {
			commands = append(commands, result.Command)
		}
	}
	return commands
}

// TaskOutcome reports one Task's terminal cycle outcome. Reason is empty for
// completed Tasks and matches the one-line reason journaled for failed and
// skipped Tasks.
type TaskOutcome struct {
	Task   string
	Status string
	Reason string
}

// TaskCycleResult reports what one Task cycle settled. Skipped counts
// Tasks left pending because a needed Task did not end completed.
// QAVerdict stays empty when the QA step did not run; when it ran it is
// the report verdict (pass, fail, partial) or a Daemon settlement
// (missing, unreadable). QAAccepted records the shared eligibility decision
// used to settle the QA Task. QAReportPath is the newest QA Report relative
// to the working tree, empty when no report exists. TerminalOutcome and
// TerminalReason identify a Run-budget end for the command that owns Run
// settlement; they stay empty for every other Task-cycle result.
// IntegratedVerificationFailure names a red integrated Run tree without changing
// the settled Tasks. BudgetDeadline is the deadline in force at return, and
// BudgetRenewedBy names the Task whose settlement established it. Both are
// empty when disabled.
type TaskCycleResult struct {
	IntegratedVerificationFailure string
	Completed, Failed, Skipped    int
	QAVerdict                     string
	QAAccepted                    bool
	QAReportPath                  string
	Outcomes                      []TaskOutcome
	TerminalOutcome               string
	TerminalReason                string
	BudgetDeadline                time.Time
	BudgetRenewedBy               string
}

type taskCycleBudget struct {
	pauses      int
	pausedAt    time.Time
	mu          sync.Mutex
	maximum     time.Duration
	deadline    time.Time
	renewedAt   time.Time
	renewedTask string
	expired     bool
	changed     chan struct{}
}

func newTaskCycleBudget(startedAt time.Time, maximum time.Duration, enabled bool) *taskCycleBudget {
	budget := &taskCycleBudget{changed: make(chan struct{})}
	if enabled && maximum > 0 {
		budget.maximum = maximum
		budget.deadline = startedAt.Add(maximum)
		budget.renewedAt = startedAt
	}
	return budget
}

func (budget *taskCycleBudget) snapshot() (deadline time.Time, renewedAt time.Time, renewedTask string, expired bool) {
	if budget == nil {
		return time.Time{}, time.Time{}, "", false
	}
	budget.mu.Lock()
	defer budget.mu.Unlock()
	return budget.deadline, budget.renewedAt, budget.renewedTask, budget.expired
}

func (budget *taskCycleBudget) renew(settledAt time.Time, taskID string) bool {
	if budget == nil {
		return false
	}
	budget.mu.Lock()
	defer budget.mu.Unlock()
	if budget.deadline.IsZero() || budget.expired || (budget.pauses == 0 && !settledAt.Before(budget.deadline)) {
		return false
	}
	budget.deadline = settledAt.Add(budget.maximum)
	budget.renewedAt = settledAt
	budget.renewedTask = taskID
	if budget.pauses > 0 {
		budget.pausedAt = settledAt
	}
	close(budget.changed)
	budget.changed = make(chan struct{})
	return true
}

// pause excludes the union of concurrent machine waits from the Run Budget.
// A resume is idempotent and the last waiter moves the current deadline.
func (budget *taskCycleBudget) pause(now time.Time) func(time.Time) {
	if budget == nil {
		return func(time.Time) {}
	}
	budget.mu.Lock()
	if budget.deadline.IsZero() || budget.expired {
		budget.mu.Unlock()
		return func(time.Time) {}
	}
	if budget.pauses == 0 {
		budget.pausedAt = now
	}
	budget.pauses++
	close(budget.changed)
	budget.changed = make(chan struct{})
	budget.mu.Unlock()
	var once sync.Once
	return func(now time.Time) {
		once.Do(func() {
			budget.mu.Lock()
			defer budget.mu.Unlock()
			budget.pauses--
			if budget.pauses == 0 {
				if !budget.expired {
					budget.deadline = budget.deadline.Add(now.Sub(budget.pausedAt))
				}
				close(budget.changed)
				budget.changed = make(chan struct{})
			}
		})
	}
}

func (budget *taskCycleBudget) expiredAt(now time.Time) bool {
	if budget == nil {
		return false
	}
	budget.mu.Lock()
	defer budget.mu.Unlock()
	if budget.deadline.IsZero() || budget.pauses > 0 {
		return false
	}
	if !now.Before(budget.deadline) {
		budget.expired = true
	}
	return budget.expired
}

func (budget *taskCycleBudget) watch(ctx context.Context, cancel context.CancelCauseFunc, newTimer func(time.Duration) (<-chan time.Time, func() bool)) {
	if newTimer == nil {
		newTimer = func(duration time.Duration) (<-chan time.Time, func() bool) {
			timer := time.NewTimer(duration)
			return timer.C, timer.Stop
		}
	}
	for {
		budget.mu.Lock()
		deadline := budget.deadline
		paused := budget.pauses > 0
		changed := budget.changed
		budget.mu.Unlock()
		if deadline.IsZero() || paused {
			select {
			case <-ctx.Done():
				return
			case <-changed:
				continue
			}
		}

		timer, stop := newTimer(time.Until(deadline))
		select {
		case <-ctx.Done():
			stopTaskCycleBudgetTimer(timer, stop)
			return
		case <-changed:
			stopTaskCycleBudgetTimer(timer, stop)
			continue
		case <-timer:
			budget.mu.Lock()
			current := budget.deadline
			expire := current.Equal(deadline) && budget.pauses == 0
			if expire {
				budget.expired = true
			}
			budget.mu.Unlock()
			if expire {
				cancel(context.DeadlineExceeded)
				return
			}
		}
	}
}

func stopTaskCycleBudgetTimer(timer <-chan time.Time, stop func() bool) {
	if stop() {
		return
	}
	select {
	case <-timer:
	default:
	}
}

// QA verdict settlements the Daemon adds beyond the report-authored
// pass/fail/partial values: a QA step that finds no report settles
// "missing" and one whose report verdict cannot be read settles
// "unreadable". The shared QA eligibility decision determines whether the
// verdict settles the gate (ADR 0015).
const (
	qaVerdictMissing    = "missing"
	qaVerdictUnreadable = "unreadable"
)

const qaPullRequestLookupTimeout = 10 * time.Second

const repeatedFailureJournalPageSize = 256

type runEventJournal interface {
	Run(context.Context, string) (store.Run, bool, error)
	ListRuns(context.Context, store.ListRunsQuery) ([]store.Run, error)
	RunEventsAfter(context.Context, string, int64, int) ([]store.JournalEvent, error)
}

// TaskCycle executes the Task Graph for one Spec as a sibling of
// ResolveCycle: each non-completed Task, in topological order, runs
// through one Agent invocation as a Batch of one, then the Task's
// Verification commands run verbatim, the Daemon settles the task status
// (ADR 0014), and a passing Task gets its own commit (ADR 0013). A failed
// Task creates no commit, its worktree changes are preserved, and the
// cycle continues with independent Tasks (generalizing ADR 0010); only
// Stop Requests and infrastructure errors halt the cycle. The Pusher and
// the Review Source resolver are never invoked for spec Runs.
func (engine *Engine) TaskCycle(ctx context.Context, plan TaskPlan) (result TaskCycleResult, err error) {
	if err := validateTaskPlan(plan); err != nil {
		return TaskCycleResult{}, err
	}
	plan.runBudget = newTaskCycleBudget(plan.RunStartedAt, plan.MaxRunDuration, plan.BudgetEnabled)
	defer func() {
		result, err = engine.taskCycleResultWithBudgetOutcome(plan, result, err)
	}()
	if plan.runBudget.expiredAt(engine.deps.Now()) {
		return result, context.DeadlineExceeded
	}
	cycleCtx, cancelCycle := context.WithCancelCause(ctx)
	watchdogDone := make(chan struct{})
	go func() {
		defer close(watchdogDone)
		plan.runBudget.watch(cycleCtx, cancelCycle, engine.deps.BudgetTimer)
	}()
	defer func() {
		cancelCycle(context.Canceled)
		<-watchdogDone
	}()
	taskPlan, qaTask, err := taskPlanWithoutQAGate(plan)
	if err != nil {
		return TaskCycleResult{}, err
	}
	taskPlan.settlementChecks = qaTask != nil
	// A serial plan has no Wave, so it has no collision to refuse. A Task
	// Worktree is based on the Run Branch tip as it stands when the Task is
	// created, so at Task Capacity 1 the previous Task has already integrated
	// and the next one starts from its result. The stale base this rule exists
	// to catch cannot form, and refusing anyway would refuse work the Run can
	// perform.
	if plan.Concurrency > 1 {
		if err := refuseTaskPlanWaveCollisions(plan); err != nil {
			return TaskCycleResult{}, err
		}
	}
	taskCapacity := plan.Concurrency
	verificationCapacity := plan.VerificationConcurrency
	plan.verificationGate = newVerificationGate(verificationCapacity)
	taskPlan.verificationGate = plan.verificationGate
	if err := engine.publishDaemonEvent(cycleCtx, plan.RunID, 0, runevent.KindDaemonStatus,
		fmt.Sprintf("Task cycle started with Task Capacity %d and Verification Capacity %d.", taskCapacity, verificationCapacity),
		map[string]any{
			"spec":                  plan.Spec.Slug,
			"tasks":                 len(plan.Tasks),
			"concurrency":           taskCapacity,
			"task_capacity":         taskCapacity,
			"verification_capacity": verificationCapacity,
		},
	); err != nil {
		return TaskCycleResult{}, err
	}
	statuses := initialTaskRunStatuses(taskPlan.Tasks)
	result, ordinal, err := engine.runTaskScheduler(cycleCtx, taskPlan, statuses)
	if err != nil {
		return result, err
	}
	if qaTask == nil && plan.RepositoryVerificationAtSettlement && strings.TrimSpace(plan.RepositoryVerification) != "" &&
		plan.Concurrency > 1 && result.Completed >= 2 && result.Failed == 0 && result.Skipped == 0 {
		result.IntegratedVerificationFailure, err = engine.verifyIntegratedRepository(cycleCtx, plan, ordinal+1)
		if err != nil {
			return result, err
		}
	}
	// QA step (ADR 0015, ADR 0091): a declared qa Task routes through the
	// existing gate only after its graph dependencies have all completed.
	// A blocked gate never enters the scheduler, so it stays pending and
	// resumable instead of being reported skipped.
	if qaTask != nil && TaskAwaitsWork(*qaTask) && taskNeedsCompleted(*qaTask, statuses) {
		if err := engine.stopTaskCycleIfRequested(cycleCtx, plan, ordinal+1); err != nil {
			return result, fmt.Errorf("stop run %q before the QA step: %w", plan.RunID, err)
		}
		ordinal++
		verdict, reportPath, accepted, err := engine.runQAGate(cycleCtx, plan, *qaTask, ordinal)
		if err != nil {
			return engine.taskCycleResultWithBudgetOutcome(plan, result, err)
		}
		result.QAVerdict = verdict
		result.QAAccepted = accepted
		result.QAReportPath = reportPath
	} else if qaTask != nil && TaskAwaitsWork(*qaTask) {
		if _, err := fmt.Fprintf(engine.deps.Progress, "QA Task %s withheld; unmet dependencies: %s\n", qaTask.ID, strings.Join(uncompletedTaskNeeds(*qaTask, statuses), ", ")); err != nil {
			return result, fmt.Errorf("write withheld QA task progress: %w", err)
		}
	}
	if plan.runBudget.expiredAt(engine.deps.Now()) {
		return result, context.DeadlineExceeded
	}
	if err := engine.publishDaemonEvent(cycleCtx, plan.RunID, 0, runevent.KindDaemonOutcome,
		fmt.Sprintf("Task cycle finished: %d completed, %d failed, %d skipped.", result.Completed, result.Failed, result.Skipped),
		map[string]any{"completed": result.Completed, "failed": result.Failed, "skipped": result.Skipped},
	); err != nil {
		return result, err
	}
	return result, nil
}

// verifyIntegratedRepository checks the Run tree after all Task integrations.
// Its failure belongs to the Run; settled Tasks and Agent Sessions stay untouched.
func (engine *Engine) verifyIntegratedRepository(ctx context.Context, plan TaskPlan, ordinal int) (string, error) {
	if plan.runBudget.expiredAt(engine.deps.Now()) {
		return "", context.DeadlineExceeded
	}
	if err := engine.stopTaskCycleIfRequested(ctx, plan, ordinal); err != nil {
		return "", err
	}
	if err := engine.deps.Runs.UpdateRunState(ctx, plan.RunID, store.StateVerifying); err != nil {
		return "", fmt.Errorf("update run %q before Integrated Repository Verification: %w", plan.RunID, err)
	}
	command := strings.TrimSpace(plan.RepositoryVerification)
	path := filepath.Join(plan.ArtifactDir, "runs", plan.RunID, "verification", "integrated-repository.log")
	request := verificationAttemptRequest{
		Step:                    "Integrated Repository Verification",
		RunID:                   plan.RunID,
		WorkDir:                 plan.WorkDir,
		ArtifactDir:             plan.ArtifactDir,
		DiagnosticPath:          path,
		BatchNumber:             ordinal,
		Attempt:                 1,
		Mode:                    verificationShared,
		Capacity:                plan.VerificationConcurrency,
		TemporaryRetryAvailable: true,
		Commands:                []string{command},
		Publish: func(ctx context.Context, summary string, payload map[string]any) error {
			return engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonVerification, summary, payload)
		},
	}
	verifyCtx, finish := engine.watchStopRequest(ctx, plan.RunID)
	outcome, err := engine.runTaskVerificationRequest(verifyCtx, plan, spec.Task{}, request)
	if err == nil && outcome.TemporaryFailure != nil {
		request.Retry = 1
		request.Mode = verificationExclusive
		request.TemporaryRetryAvailable = false
		outcome, err = engine.runTaskVerificationRequest(verifyCtx, plan, spec.Task{}, request)
	}
	stopped := finish()
	if stopped {
		return "", ErrStopRequested
	}
	if err != nil {
		return "", err
	}
	if err := engine.stopTaskCycleIfRequested(ctx, plan, ordinal); err != nil {
		return "", err
	}
	if plan.runBudget.expiredAt(engine.deps.Now()) {
		return "", context.DeadlineExceeded
	}
	verdict := "passed"
	failure := ""
	if outcome.Failure != "" {
		verdict = "failed"
		failure = fmt.Sprintf("Integrated Repository Verification failed: %s; diagnostics: %s", command, path)
	}
	if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonVerification,
		fmt.Sprintf("Integrated Repository Verification %s: %s.", verdict, command),
		map[string]any{"command": command, "diagnostic_path": path, "verdict": verdict},
	); err != nil {
		return "", err
	}
	return failure, nil
}

func (engine *Engine) taskCycleResultWithBudgetOutcome(plan TaskPlan, result TaskCycleResult, err error) (TaskCycleResult, error) {
	deadline, renewedAt, renewedTask, expired := plan.runBudget.snapshot()
	result.BudgetDeadline = deadline
	result.BudgetRenewedBy = renewedTask
	if deadline.IsZero() {
		return result, err
	}
	now := engine.deps.Now()
	if !expired && now.Before(deadline) {
		return result, err
	}
	plan.runBudget.expiredAt(now)
	result.TerminalOutcome = store.StateBudgetExceeded
	result.TerminalReason = budgetExceededReason(plan.MaxRunDuration, now.Sub(renewedAt), renewedTask)
	if !errors.Is(err, context.DeadlineExceeded) {
		err = errors.Join(err, context.DeadlineExceeded)
	}
	return result, err
}

func budgetExceededReason(maximum time.Duration, elapsed time.Duration, renewedTask string) string {
	if elapsed < 0 {
		elapsed = 0
	}
	reason := fmt.Sprintf("Run Budget exceeded: configured maximum %s; elapsed %s", maximum, elapsed)
	if renewedTask != "" {
		reason += fmt.Sprintf(" since Task %s settled", renewedTask)
	}
	return publicOutcomeReason(
		reason+".",
		"The Run Budget was exhausted.",
	)
}

// RefuseWaveCollisions rejects a graph that would share files within a Wave
// when taskCapacity permits parallel execution, before a Run is recorded.
func RefuseWaveCollisions(repoRoot string, graph *spec.Graph, taskCapacity int) error {
	if taskCapacity <= 1 {
		return nil
	}
	collisions, err := spec.Collisions(repoRoot, graph)
	if err != nil {
		return fmt.Errorf("inspect Task Graph Wave collisions before Run: %w", err)
	}
	if len(collisions) == 0 {
		return nil
	}
	return fmt.Errorf("Tasks would collide in one Wave at Task Capacity %d: %s", taskCapacity, waveCollisionDetails(collisions))
}

func refuseTaskPlanWaveCollisions(plan TaskPlan) error {
	collisions, err := spec.Collisions(plan.WorkDir, &spec.Graph{
		Spec:  plan.Spec,
		Tasks: plan.Tasks,
	})
	if err != nil {
		return fmt.Errorf("task cycle: inspect Task Graph Wave collisions before dispatch: %w", err)
	}
	if len(collisions) == 0 {
		return nil
	}
	return fmt.Errorf("task cycle: refuse Wave before dispatch because Tasks collide: %s", waveCollisionDetails(collisions))
}

func waveCollisionDetails(collisions []spec.WaveCollision) string {
	details := make([]string, 0, len(collisions))
	for _, collision := range collisions {
		details = append(details, fmt.Sprintf(
			"Task %s and Task %s share repository files: %s; %s",
			collision.First,
			collision.Second,
			collision.SharedPathList(),
			collision.ResolvingEdge(),
		))
	}
	return strings.Join(details, "; ")
}

func taskPlanWithoutQAGate(plan TaskPlan) (TaskPlan, *spec.Task, error) {
	taskPlan := plan
	taskPlan.Tasks = make([]spec.Task, 0, len(plan.Tasks))
	var qaTask *spec.Task
	for _, task := range plan.Tasks {
		if !TaskIsQAGate(task) {
			taskPlan.Tasks = append(taskPlan.Tasks, task)
			continue
		}
		if qaTask != nil {
			return TaskPlan{}, nil, fmt.Errorf("task cycle: multiple QA gate Tasks %q and %q cannot be routed", qaTask.ID, task.ID)
		}
		taskCopy := task
		qaTask = &taskCopy
	}
	return taskPlan, qaTask, nil
}

type taskRunStatus string

const (
	taskRunPending   taskRunStatus = "pending"
	taskRunRunning   taskRunStatus = "running"
	taskRunCompleted taskRunStatus = "completed"
	taskRunFailed    taskRunStatus = "failed"
	taskRunSkipped   taskRunStatus = "skipped"
)

const (
	taskNoOpShapeEmptyStageable = "empty_stageable"
	taskNoOpShapeSpecRootOnly   = "spec_root_only"
	taskPreconditionExcerptMax  = 1024
)

type taskWorkerResult struct {
	task             spec.Task
	ordinal          int
	status           spec.Status
	reason           string
	taskPlan         TaskPlan
	taskRef          runworktree.TaskRef
	usesTaskWorktree bool
	err              error
}

func (engine *Engine) runTaskScheduler(ctx context.Context, plan TaskPlan, statuses map[string]taskRunStatus) (TaskCycleResult, int, error) {
	result := TaskCycleResult{}
	concurrency := plan.Concurrency
	useTaskWorktrees := concurrency > 1 && hasParallelTaskPotential(plan.Tasks, statuses)
	results := make(chan taskWorkerResult)
	running := 0
	ordinal := 0
	var stopErr error
	var fatalErr error

	for {
		if fatalErr == nil && stopErr == nil {
			skipped, err := engine.skipBlockedTasks(ctx, plan, statuses, &result)
			if err != nil {
				return result, ordinal, err
			}
			_ = skipped
			for running < concurrency {
				task, ok := nextReadyTask(plan.Tasks, statuses)
				if !ok {
					break
				}
				if err := taskStartBoundary(ctx, engine, plan, ordinal, task.ID); err != nil {
					stopErr = err
					break
				}
				ordinal++
				statuses[task.ID] = taskRunRunning
				running++
				go func(task spec.Task, ordinal int) {
					results <- engine.executeTaskWorker(ctx, plan, task, ordinal, useTaskWorktrees)
				}(task, ordinal)
			}
		}

		if running == 0 {
			switch {
			case fatalErr != nil:
				return result, ordinal, fatalErr
			case stopErr != nil:
				return result, ordinal, stopErr
			case allTaskRunStatusesTerminal(statuses):
				return result, ordinal, nil
			default:
				// A valid graph should not get here. If it does, keep the
				// shipped behavior by reporting remaining Tasks skipped.
				if err := engine.skipPendingTasks(ctx, plan, statuses, &result); err != nil {
					return result, ordinal, err
				}
			}
			continue
		}

		workerResult := <-results
		running--
		if workerResult.err != nil {
			statuses[workerResult.task.ID] = taskRunFailed
			// A worker that ended on a Stop Request is not an
			// infrastructure failure: it starts nothing new, yet the Tasks
			// already in flight still settle and integrate before the Run
			// reaches Stopped.
			if isStop(ctx, workerResult.err) {
				if stopErr == nil {
					stopErr = workerResult.err
				}
				continue
			}
			if fatalErr == nil {
				fatalErr = workerResult.err
			}
			continue
		}
		if fatalErr != nil {
			continue
		}
		settled, reason, err := engine.integrateTaskSettlement(ctx, plan, workerResult)
		if err != nil {
			if fatalErr == nil {
				fatalErr = err
			}
			continue
		}
		if settled == spec.StatusCompleted {
			statuses[workerResult.task.ID] = taskRunCompleted
			result.Completed++
		} else {
			statuses[workerResult.task.ID] = taskRunFailed
			result.Failed++
		}
		result.Outcomes = append(result.Outcomes, TaskOutcome{
			Task:   workerResult.task.ID,
			Status: string(settled),
			Reason: reason,
		})
		plan.runBudget.renew(engine.deps.Now(), workerResult.task.ID)
		if stopErr == nil {
			if err := engine.stopTaskCycleIfRequested(ctx, plan, workerResult.ordinal); err != nil {
				stopErr = fmt.Errorf("stop run %q after Task %s settlement: %w", plan.RunID, workerResult.task.ID, err)
			}
		}
	}
}

func (engine *Engine) executeTaskWorker(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int, usesTaskWorktree bool) taskWorkerResult {
	if task.Type == spec.TaskTypeQA {
		return taskWorkerResult{
			task:    task,
			ordinal: ordinal,
			err:     fmt.Errorf("refuse to schedule QA gate Task %q as Agent work", task.ID),
		}
	}
	taskPlan := plan
	var taskRef runworktree.TaskRef
	if usesTaskWorktree {
		var err error
		taskRef, err = engine.deps.TaskWorktrees.CreateTask(ctx, plan.RunWorktree, task.ID, runworktree.TaskCreateOptions{
			CopyList:        plan.CopyList,
			Bootstrap:       plan.Bootstrap,
			BootstrapOutput: plan.BootstrapOutput,
			Concurrency:     plan.Concurrency,
		})
		if err != nil {
			var bootstrapErr *runworktree.BootstrapError
			if errors.As(err, &bootstrapErr) && strings.TrimSpace(taskRef.Path) != "" {
				taskPlan = taskPlanForTaskWorktree(plan, task, taskRef)
				reason := err.Error()
				if settleErr := engine.settleTask(ctx, taskPlan, task, ordinal, spec.StatusFailed, reason); settleErr != nil {
					return taskWorkerResult{task: task, ordinal: ordinal, usesTaskWorktree: true, taskRef: taskRef, err: settleErr}
				}
				fmt.Fprintf(engine.deps.Progress, "Task %s failed: %s\n", task.ID, reason)
				return taskWorkerResult{
					task:             task,
					ordinal:          ordinal,
					status:           spec.StatusFailed,
					reason:           reason,
					taskPlan:         taskPlan,
					taskRef:          taskRef,
					usesTaskWorktree: true,
				}
			}
			return taskWorkerResult{task: task, ordinal: ordinal, usesTaskWorktree: true, err: err}
		}
		taskPlan = taskPlanForTaskWorktree(plan, task, taskRef)
	}
	precondition, required, preconditionErr := engine.verifyRepositoryPrecondition(ctx, taskPlan, task, ordinal)
	if preconditionErr != nil {
		return taskWorkerResult{task: task, ordinal: ordinal, usesTaskWorktree: usesTaskWorktree, taskRef: taskRef, err: preconditionErr}
	}
	enteredOnRedRepository := required && precondition.CommandFailure != nil && authorizationNamesPreconditionRepair(plan.Authorization, task.ID)
	if required && precondition.Failure != "" && !enteredOnRedRepository {
		reason := repositoryPreconditionFailureReason(precondition)
		if settleErr := engine.settleTask(ctx, taskPlan, task, ordinal, spec.StatusFailed, reason); settleErr != nil {
			return taskWorkerResult{task: task, ordinal: ordinal, usesTaskWorktree: usesTaskWorktree, taskRef: taskRef, err: settleErr}
		}
		fmt.Fprintf(engine.deps.Progress, "Task %s failed: %s\n", task.ID, reason)
		return taskWorkerResult{
			task:             task,
			ordinal:          ordinal,
			status:           spec.StatusFailed,
			reason:           reason,
			taskPlan:         taskPlan,
			taskRef:          taskRef,
			usesTaskWorktree: usesTaskWorktree,
		}
	}
	requiredRepositoryVerification := ""
	if enteredOnRedRepository || plan.RepositoryVerificationAtSettlement {
		requiredRepositoryVerification = strings.TrimSpace(plan.RepositoryVerification)
	}
	probe, probeErr := engine.verifyTaskPreWork(ctx, taskPlan, task, ordinal)
	if probeErr != nil {
		return taskWorkerResult{task: task, ordinal: ordinal, usesTaskWorktree: usesTaskWorktree, taskRef: taskRef, err: probeErr}
	}
	if publishErr := engine.publishPreWorkProbeFindings(ctx, taskPlan, task, ordinal, probe); publishErr != nil {
		return taskWorkerResult{task: task, ordinal: ordinal, usesTaskWorktree: usesTaskWorktree, taskRef: taskRef, err: publishErr}
	}
	if reason := preWorkProbeFailureReason(probe); reason != "" {
		if settleErr := engine.settleTask(ctx, taskPlan, task, ordinal, spec.StatusFailed, reason, taskSettlementDetail{keptWork: new(false)}); settleErr != nil {
			return taskWorkerResult{task: task, ordinal: ordinal, usesTaskWorktree: usesTaskWorktree, taskRef: taskRef, err: settleErr}
		}
		fmt.Fprintf(engine.deps.Progress, "Task %s failed: %s\n", task.ID, reason)
		return taskWorkerResult{
			task:             task,
			ordinal:          ordinal,
			status:           spec.StatusFailed,
			reason:           reason,
			taskPlan:         taskPlan,
			taskRef:          taskRef,
			usesTaskWorktree: usesTaskWorktree,
		}
	}
	if taskPlan.settlementChecks {
		findings, err := engine.deps.SettlementChecker.RefusingFindings(taskPlan.SpecsRoot, taskPlan.WorkDir, taskPlan.Spec.Slug)
		if err != nil {
			reason := fmt.Sprintf("spec consistency baseline: %v", err)
			if settleErr := engine.settleTask(ctx, taskPlan, task, ordinal, spec.StatusFailed, reason); settleErr != nil {
				return taskWorkerResult{task: task, ordinal: ordinal, usesTaskWorktree: usesTaskWorktree, taskRef: taskRef, err: settleErr}
			}
			fmt.Fprintf(engine.deps.Progress, "Task %s failed: %s\n", task.ID, reason)
			return taskWorkerResult{task: task, ordinal: ordinal, status: spec.StatusFailed, reason: reason, taskPlan: taskPlan, taskRef: taskRef, usesTaskWorktree: usesTaskWorktree}
		}
		taskPlan.specConsistencyBaseline = make(map[string]struct{}, len(findings))
		for _, finding := range findings {
			taskPlan.specConsistencyBaseline[speccheck.RefusalReason(finding)] = struct{}{}
		}
	}
	owner, ownerErr := engine.taskAgentSessionOwner(ctx, taskPlan, task, ordinal)
	if ownerErr != nil {
		return taskWorkerResult{task: task, ordinal: ordinal, usesTaskWorktree: usesTaskWorktree, taskRef: taskRef, err: ownerErr}
	}
	settled, reason, err := engine.executeTask(ctx, taskPlan, task, ordinal, owner, requiredRepositoryVerification)
	if owner != nil {
		if closeErr := owner.Close(context.WithoutCancel(ctx)); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close Agent Session for run %q Task %s: %w", plan.RunID, task.ID, closeErr))
		}
	} else if usesTaskWorktree {
		if closeErr := engine.deps.Runner.EndSession(context.WithoutCancel(ctx), taskPlan.Runtime, taskPlan.Session); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close Agent Session for run %q Task %s: %w", plan.RunID, task.ID, closeErr))
		}
	}
	return taskWorkerResult{
		task:             task,
		ordinal:          ordinal,
		status:           settled,
		reason:           reason,
		taskPlan:         taskPlan,
		taskRef:          taskRef,
		usesTaskWorktree: usesTaskWorktree,
		err:              err,
	}
}

func (engine *Engine) integrateTaskSettlement(ctx context.Context, plan TaskPlan, result taskWorkerResult) (spec.Status, string, error) {
	if result.status != spec.StatusCompleted || !result.usesTaskWorktree {
		return result.status, result.reason, nil
	}
	integration, err := engine.deps.TaskWorktrees.IntegrateTask(ctx, plan.RunWorktree, result.taskRef)
	if err != nil {
		return "", "", fmt.Errorf("integrate Task %s into Run Branch: %w", result.task.ID, err)
	}
	if integration.Mode == runworktree.ModeTaskConflict {
		reason := strings.TrimSpace(integration.Reason)
		if reason == "" {
			reason = "unknown conflict"
		}
		reason = "integration conflict: " + reason
		if err := engine.settleTask(ctx, result.taskPlan, result.task, result.ordinal, spec.StatusFailed, reason); err != nil {
			return "", "", err
		}
		fmt.Fprintf(engine.deps.Progress, "Task %s failed: %s\n", result.task.ID, reason)
		return spec.StatusFailed, reason, nil
	}
	if err := engine.deps.TaskWorktrees.CleanupTask(ctx, result.taskRef); err != nil {
		return "", "", fmt.Errorf("cleanup Task Worktree for %s: %w", result.task.ID, err)
	}
	return spec.StatusCompleted, "", nil
}

func initialTaskRunStatuses(tasks []spec.Task) map[string]taskRunStatus {
	statuses := make(map[string]taskRunStatus, len(tasks))
	for _, task := range tasks {
		if !TaskAwaitsWork(task) {
			statuses[task.ID] = taskRunCompleted
			continue
		}
		statuses[task.ID] = taskRunPending
	}
	return statuses
}

func hasParallelTaskPotential(tasks []spec.Task, statuses map[string]taskRunStatus) bool {
	remaining := make([]spec.Task, 0, len(tasks))
	for _, task := range tasks {
		if statuses[task.ID] != taskRunCompleted {
			remaining = append(remaining, task)
		}
	}
	for left := 0; left < len(remaining); left++ {
		for right := left + 1; right < len(remaining); right++ {
			if !taskDependsOn(remaining[left].ID, remaining[right].ID, tasks) && !taskDependsOn(remaining[right].ID, remaining[left].ID, tasks) {
				return true
			}
		}
	}
	return false
}

func taskDependsOn(taskID string, needID string, tasks []spec.Task) bool {
	byID := make(map[string]spec.Task, len(tasks))
	for _, task := range tasks {
		byID[task.ID] = task
	}
	seen := map[string]bool{}
	var visit func(string) bool
	visit = func(id string) bool {
		if seen[id] {
			return false
		}
		seen[id] = true
		task, found := byID[id]
		if !found {
			return false
		}
		for _, need := range task.Needs {
			if need == needID || visit(need) {
				return true
			}
		}
		return false
	}
	return visit(taskID)
}

func taskStartBoundary(ctx context.Context, engine *Engine, plan TaskPlan, ordinal int, taskID string) error {
	if err := ctx.Err(); err != nil {
		if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
			return fmt.Errorf("publish stop event for run %q before Task %s: %w", plan.RunID, taskID, errors.Join(err, publishErr))
		}
		return fmt.Errorf("stop run %q before Task %s: %w", plan.RunID, taskID, err)
	}
	if err := engine.stopTaskCycleIfRequested(ctx, plan, ordinal); err != nil {
		return fmt.Errorf("stop run %q before Task %s: %w", plan.RunID, taskID, err)
	}
	return nil
}

func (engine *Engine) stopTaskCycleIfRequested(ctx context.Context, plan TaskPlan, ordinal int) error {
	if err := engine.stopIfRequested(ctx, plan.RunID, ordinal); err != nil {
		return err
	}
	if plan.runBudget.expiredAt(engine.deps.Now()) {
		return context.DeadlineExceeded
	}
	return nil
}

func nextReadyTask(tasks []spec.Task, statuses map[string]taskRunStatus) (spec.Task, bool) {
	for _, task := range tasks {
		if statuses[task.ID] != taskRunPending {
			continue
		}
		if taskNeedsCompleted(task, statuses) {
			return task, true
		}
	}
	return spec.Task{}, false
}

func taskNeedsCompleted(task spec.Task, statuses map[string]taskRunStatus) bool {
	for _, need := range task.Needs {
		if statuses[need] != taskRunCompleted {
			return false
		}
	}
	return true
}

func uncompletedTaskNeeds(task spec.Task, statuses map[string]taskRunStatus) []string {
	var uncompleted []string
	for _, need := range task.Needs {
		if statuses[need] != taskRunCompleted {
			uncompleted = append(uncompleted, need)
		}
	}
	return uncompleted
}

func (engine *Engine) skipBlockedTasks(ctx context.Context, plan TaskPlan, statuses map[string]taskRunStatus, result *TaskCycleResult) (bool, error) {
	skippedAny := false
	for {
		skippedPass := false
		for _, task := range plan.Tasks {
			if statuses[task.ID] != taskRunPending {
				continue
			}
			if !hasTerminalFailedNeed(task, statuses) {
				continue
			}
			reason, err := engine.skipTask(ctx, plan.RunID, task, statuses)
			if err != nil {
				return skippedAny, err
			}
			result.Skipped++
			result.Outcomes = append(result.Outcomes, TaskOutcome{Task: task.ID, Status: string(taskRunSkipped), Reason: reason})
			skippedPass = true
			skippedAny = true
		}
		if !skippedPass {
			return skippedAny, nil
		}
	}
}

func (engine *Engine) skipPendingTasks(ctx context.Context, plan TaskPlan, statuses map[string]taskRunStatus, result *TaskCycleResult) error {
	for _, task := range plan.Tasks {
		if statuses[task.ID] != taskRunPending {
			continue
		}
		reason, err := engine.skipTask(ctx, plan.RunID, task, statuses)
		if err != nil {
			return err
		}
		result.Skipped++
		result.Outcomes = append(result.Outcomes, TaskOutcome{Task: task.ID, Status: string(taskRunSkipped), Reason: reason})
	}
	return nil
}

func (engine *Engine) skipTask(ctx context.Context, runID string, task spec.Task, statuses map[string]taskRunStatus) (string, error) {
	unmet := unmetRunNeeds(task, statuses)
	reason := fmt.Sprintf("needs not completed: %s", strings.Join(unmet, ", "))
	statuses[task.ID] = taskRunSkipped
	fmt.Fprintf(engine.deps.Progress, "Task %s skipped: %s\n", task.ID, reason)
	return reason, engine.publishTaskEvent(ctx, runID, 0, task.ID, runevent.KindDaemonTask,
		fmt.Sprintf("Task %s skipped: %s", task.ID, reason),
		map[string]any{"task": task.ID, "phase": "skipped", "reason": reason},
	)
}

func hasTerminalFailedNeed(task spec.Task, statuses map[string]taskRunStatus) bool {
	for _, need := range task.Needs {
		if statuses[need] == taskRunFailed || statuses[need] == taskRunSkipped {
			return true
		}
	}
	return false
}

func unmetRunNeeds(task spec.Task, statuses map[string]taskRunStatus) []string {
	var unmet []string
	for _, need := range task.Needs {
		if statuses[need] != taskRunCompleted {
			unmet = append(unmet, need)
		}
	}
	return unmet
}

func allTaskRunStatusesTerminal(statuses map[string]taskRunStatus) bool {
	for _, status := range statuses {
		switch status {
		case taskRunCompleted, taskRunFailed, taskRunSkipped:
		default:
			return false
		}
	}
	return true
}

func taskPlanForTaskWorktree(plan TaskPlan, task spec.Task, taskRef runworktree.TaskRef) TaskPlan {
	taskPlan := plan
	taskPlan.WorkDir = taskRef.Path
	taskPlan.Session = agent.SessionRefForTask(plan.RunID, task.ID, taskRef.Path)
	taskSpecsRoot := specsRootForTaskWorkDir(plan, taskRef.Path)
	taskPlan.Spec = specForSpecsRoot(plan, taskSpecsRoot)
	taskPlan.SpecsRoot = taskSpecsRoot
	return taskPlan
}

func specsRootForTaskWorkDir(plan TaskPlan, workDir string) string {
	if rel, err := filepath.Rel(plan.WorkDir, plan.SpecsRoot); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel) {
		return filepath.Join(workDir, rel)
	}
	return plan.SpecsRoot
}

func specForSpecsRoot(plan TaskPlan, specsRoot string) spec.Spec {
	specRef := plan.Spec
	if rel, err := filepath.Rel(plan.SpecsRoot, plan.Spec.Dir); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel) {
		specRef.Dir = filepath.Join(specsRoot, rel)
	}
	return specRef
}

// executeTask runs one Task end to end: before-snapshot, Agent, reload,
// Verification, settlement, and the Task commit on success. It returns
// the settled status; the returned error is reserved for Stop Requests
// and infrastructure failures, which halt the cycle.
func (engine *Engine) executeTask(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int, owner *agentSessionOwner, requiredRepositoryVerification string) (spec.Status, string, error) {
	// The before-snapshot is taken before the Agent starts, so anything
	// already dirty — pre-existing user work or a failed Task's preserved
	// changes — never reaches this Task's commit.
	before, err := engine.deps.Worktree.Snapshot(ctx, plan.WorkDir)
	if err != nil {
		return "", "", err
	}
	verificationFailed := false
	failure, err := engine.runTaskAgent(ctx, plan, &task, ordinal, owner)
	if err != nil {
		return "", "", err
	}
	if failure == "" {
		retryUsed := false
		verificationTask := taskWithRequiredRepositoryVerification(task, requiredRepositoryVerification)
		verification, verifyErr := engine.verifyTaskWithRepository(ctx, plan, verificationTask, ordinal, 1, &retryUsed, requiredRepositoryVerification, before)
		if verifyErr != nil {
			return "", "", verifyErr
		}
		if verification.Failure != "" {
			if verification.TemporaryFailure != nil {
				failure = taskVerificationFailureReason(verification)
				verificationFailed = true
			} else {
				failure, err = engine.repairTaskVerification(ctx, plan, &task, ordinal, verification, owner)
				if err != nil {
					return "", "", err
				}
				if failure == "" {
					verificationTask = taskWithRequiredRepositoryVerification(task, requiredRepositoryVerification)
					final, verifyErr := engine.verifyTaskWithRepository(ctx, plan, verificationTask, ordinal, 2, &retryUsed, requiredRepositoryVerification, before)
					if verifyErr != nil {
						return "", "", verifyErr
					}
					failure = taskVerificationFailureReason(final)
					verificationFailed = final.Failure != ""
				}
			}
		}
	}
	var commit taskCommitPreparation
	if failure == "" {
		commit, err = engine.prepareTaskCommit(ctx, plan, task, before)
		if err != nil {
			return "", "", err
		}
		if err := engine.publishDroppedStagePaths(ctx, plan.RunID, ordinal, task.ID, "task file", commit.dropped); err != nil {
			return "", "", err
		}
		lostStagePaths := make([]DroppedStagePath, 0, len(commit.dropped))
		for _, drop := range commit.dropped {
			if drop.Lost {
				lostStagePaths = append(lostStagePaths, drop)
			}
		}
		// Refusals are published before settlement so a lost output can fail
		// the Task without losing the existing console line or Run Event.
		commit.dropped = nil
		if len(lostStagePaths) > 0 {
			failure = lostStagePathsFailureReason(lostStagePaths)
		} else if authorizationErr := spec.RequireGovernedOperation(plan.Authorization, spec.AuthorizationOperationImplement, commit.governedMutation); authorizationErr != nil {
			failure = fmt.Sprintf("Task governed mutation refused: %v", authorizationErr)
		} else if authorizationErr := spec.RequireGovernedOperation(plan.Authorization, spec.AuthorizationOperationCommit, commit.governedMutation); authorizationErr != nil {
			failure = fmt.Sprintf("Task commit refused: %v", authorizationErr)
		}
	}
	settled := spec.StatusCompleted
	if failure != "" {
		settled = spec.StatusFailed
	}
	detail := taskSettlementDetail{verificationFailed: verificationFailed}
	if failure != "" {
		// A Verification Rerun reads whether this failed Task left its own
		// work in the worktree, so another failed Task's edits are never
		// settled as the rerun's.
		after, err := engine.deps.Worktree.Snapshot(ctx, plan.WorkDir)
		if err != nil {
			return "", "", err
		}
		taskFile := filepath.ToSlash(artifactCommitPath(plan, filepath.Join(plan.SpecsRoot, task.File)))
		work := slices.DeleteFunc(diffSnapshots(before, after), func(path string) bool { return filepath.ToSlash(path) == taskFile })
		detail.keptWork = new(len(work) != 0)
		if verificationFailed && *detail.keptWork {
			detail.workDigest, err = rerunWorkDigest(ctx, plan.WorkDir, work)
			if err != nil {
				fmt.Fprintf(engine.deps.Progress, "Task %s cannot prove its kept work for a Verification Rerun: %v\n", task.ID, err)
			}
		}
	}
	if err := engine.settleTask(ctx, plan, task, ordinal, settled, failure, detail); err != nil {
		return "", "", err
	}
	if failure != "" {
		// No commit for a failed Task; its worktree changes are preserved
		// and the cycle continues with independent Tasks.
		fmt.Fprintf(engine.deps.Progress, "Task %s failed: %s\n", task.ID, failure)
		return settled, failure, nil
	}
	if err := engine.commitTask(ctx, plan, task, ordinal, commit); err != nil {
		return "", "", err
	}
	fmt.Fprintf(engine.deps.Progress, "Task %s completed.\n", task.ID)
	return settled, "", nil
}

// scanTaskCommitPaths reads exactly the prepared paths relative to HEAD.
// Missing paths contribute nothing; Git and read errors halt the Run.
func scanTaskCommitPaths(ctx context.Context, workDir string, paths []string) ([]secretscan.Match, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("scan Task commit paths: %w", err)
	}
	if len(paths) == 0 {
		return nil, nil
	}
	// Do not attach Git's output to errors: a partial diff can hold a secret.
	gitOutput := func(args ...string) ([]byte, error) {
		cmdArgs := append([]string{"-C", workDir, "-c", "core.fsmonitor=false"}, args...)
		return exec.CommandContext(ctx, "git", cmdArgs...).Output()
	}
	tree, err := gitOutput(append([]string{"ls-tree", "-r", "--name-only", "-z", "HEAD", "--"}, paths...)...)
	if err != nil {
		return nil, fmt.Errorf("read HEAD paths for Task Secret Scan: %w", err)
	}
	tracked := make(map[string]bool)
	for _, path := range strings.Split(string(tree), "\x00") {
		tracked[path] = true
	}
	var matches []secretscan.Match
	var diffPaths []string
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("scan Task commit paths: %w", err)
		}
		_, err := os.Stat(filepath.Join(workDir, path))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("inspect Task commit path %q: %w", path, err)
		}
		if tracked[path] {
			diffPaths = append(diffPaths, path)
			continue
		}
		content, err := os.ReadFile(filepath.Join(workDir, path))
		if err != nil {
			return nil, fmt.Errorf("scan Task commit path %q: %w", path, err)
		}
		matches = append(matches, secretscan.ScanContent(path, content)...)
	}
	if len(diffPaths) > 0 {
		patch, err := gitOutput(append([]string{"diff", "--no-color", "--no-ext-diff", "--no-renames", "-U0", "HEAD", "--"}, diffPaths...)...)
		if err != nil {
			return nil, fmt.Errorf("read Task commit diff for Secret Scan: %w", err)
		}
		matches = append(matches, secretscan.ScanAddedLines(patch)...)
	}
	return matches, nil
}

func taskWithRequiredRepositoryVerification(task spec.Task, required string) spec.Task {
	required = strings.TrimSpace(required)
	if required == "" {
		return task
	}
	commands := append([]string(nil), task.Verification...)
	for index, command := range commands {
		if strings.TrimSpace(command) == required {
			commands[index] = required
			task.Verification = commands
			return task
		}
	}
	task.Verification = append(commands, required)
	return task
}

func taskVerificationFailureReason(outcome verificationAttemptOutcome) string {
	reason := verificationAttemptFailureReason(outcome.CommandFailures, outcome.UnknownCause)
	if reason != "" {
		return reason
	}
	if reason := verificationTerminalReason(outcome.CommandFailure); reason != "" {
		return reason
	}
	return terminalReasonLine(outcome.Failure)
}

func (engine *Engine) verifyRepositoryPrecondition(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int) (verificationAttemptOutcome, bool, error) {
	command, required := repositoryVerificationCommand(task, plan.RepositoryVerification)
	if !required {
		return verificationAttemptOutcome{}, false, nil
	}
	if err := engine.deps.Runs.UpdateRunState(ctx, plan.RunID, store.StateVerifying); err != nil {
		return verificationAttemptOutcome{}, true, fmt.Errorf("update run %q to state %q before Task %s repository precondition: %w", plan.RunID, store.StateVerifying, task.ID, err)
	}
	request := verificationAttemptRequest{
		Step:                  fmt.Sprintf("Task %s repository precondition", task.ID),
		RunID:                 plan.RunID,
		WorkDir:               plan.WorkDir,
		ArtifactDir:           plan.ArtifactDir,
		DiagnosticPath:        repositoryPreconditionOutputPath(plan.ArtifactDir, plan.RunID, ordinal),
		BatchNumber:           ordinal,
		WorkItem:              task.ID,
		Attempt:               1,
		Mode:                  verificationShared,
		Capacity:              plan.VerificationConcurrency,
		Commands:              []string{command},
		FailureClassification: runevent.VerificationClassificationPrecondition,
		FailureReason:         runevent.VerificationReasonRepositoryNotGreenOnEntry,
		Publish: func(ctx context.Context, summary string, payload map[string]any) error {
			if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonVerification, summary, payload); err != nil {
				return fmt.Errorf("publish repository precondition event for run %q Task %s: %w", plan.RunID, task.ID, err)
			}
			return nil
		},
	}
	outcome, err := engine.runTaskVerificationRequest(ctx, plan, task, request)
	return outcome, true, err
}

func repositoryVerificationCommand(task spec.Task, configured string) (string, bool) {
	configured = strings.TrimSpace(configured)
	if configured == "" {
		return "", false
	}
	for _, command := range task.Verification {
		if strings.TrimSpace(command) == configured {
			return command, true
		}
	}
	return "", false
}

func repositoryPreconditionOutputPath(artifactDir string, runID string, batchNumber int) string {
	return filepath.Join(artifactDir, "runs", runID, "verification", fmt.Sprintf("batch-%03d-precondition.log", batchNumber))
}

// ValidatePreconditionRepairs checks the frozen authorization against the
// committed Task Graph and configured repository command before a Run starts.
func ValidatePreconditionRepairs(authorization spec.AuthorizationResolution, specSlug string, tasks []spec.Task, configured string) error {
	repairs := authorization.Record.PreconditionRepairs
	if len(repairs) == 0 {
		return nil
	}
	if authorization.Outcome != spec.AuthorizationGranted {
		detail := strings.TrimSpace(authorization.Reason.Detail)
		if detail == "" {
			detail = fmt.Sprintf("authorization outcome is %q", authorization.Outcome)
		}
		return fmt.Errorf(
			"precondition repair Task %q is not authorized because record %q is not operative: %s",
			repairs[0],
			authorization.Record.Source.Path,
			detail,
		)
	}
	tasksByID := make(map[string]spec.Task, len(tasks))
	for _, task := range tasks {
		tasksByID[task.ID] = task
	}
	configured = strings.TrimSpace(configured)
	for _, taskID := range repairs {
		task, ok := tasksByID[taskID]
		if !ok {
			return fmt.Errorf("precondition repair Task %q is not a Task in Spec %q", taskID, specSlug)
		}
		if task.Status == spec.StatusCompleted {
			continue
		}
		if !taskCarriesExactVerificationCommand(task, configured) {
			command := configured
			if command == "" {
				command = "<empty>"
			}
			return fmt.Errorf(
				"precondition repair Task %q does not carry configured repository command %q verbatim",
				taskID,
				command,
			)
		}
	}
	return nil
}

func taskCarriesExactVerificationCommand(task spec.Task, configured string) bool {
	for _, command := range task.Verification {
		if command == configured {
			return true
		}
	}
	return false
}

func authorizationNamesPreconditionRepair(authorization spec.AuthorizationResolution, taskID string) bool {
	if authorization.Outcome != spec.AuthorizationGranted {
		return false
	}
	for _, repairTaskID := range authorization.Record.PreconditionRepairs {
		if repairTaskID == taskID {
			return true
		}
	}
	return false
}

func repositoryPreconditionFailureReason(outcome verificationAttemptOutcome) string {
	commandErr := outcome.CommandFailure
	if commandErr == nil {
		return terminalReasonLine("repository not green on entry: " + outcome.Failure)
	}
	command := strings.TrimSpace(commandErr.Command)
	if command == "" {
		command = "<unknown>"
	}
	diagnostics := strings.TrimSpace(commandErr.OutputPath)
	if diagnostics == "" {
		diagnostics = "unavailable"
	}
	excerpt := verificationOutputTail(commandErr.OutputPath, taskPreconditionExcerptMax)
	if excerpt == "" {
		excerpt = "unavailable"
	}
	return terminalReasonLine(fmt.Sprintf(
		"repository not green on entry: command %q exited with %s; output: %s; diagnostics: %s",
		command,
		verificationExitStatus(commandErr),
		excerpt,
		diagnostics,
	))
}

func (engine *Engine) verifyTaskPreWork(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int) (VerificationProbe, error) {
	probe := VerificationProbe{TaskID: task.ID, Commands: make([]CommandVerdict, 0, len(task.Verification))}
	if len(task.Verification) == 0 {
		return probe, nil
	}
	if err := engine.deps.Runs.UpdateRunState(ctx, plan.RunID, store.StateVerifying); err != nil {
		return VerificationProbe{}, fmt.Errorf("update run %q to state %q before Task %s pre-work Verification probe: %w", plan.RunID, store.StateVerifying, task.ID, err)
	}
	request := verificationAttemptRequest{
		Step:        fmt.Sprintf("Task %s pre-work probe", task.ID),
		RunID:       plan.RunID,
		BatchNumber: ordinal,
		WorkItem:    task.ID,
		Attempt:     1,
		Mode:        verificationShared,
		Capacity:    plan.VerificationConcurrency,
	}
	if plan.verificationGate == nil {
		return VerificationProbe{}, fmt.Errorf("probe run %q Task %s: Verification gate is required", plan.RunID, task.ID)
	}
	release, err := engine.acquireVerificationCapacity(ctx, plan, task, request)
	if err != nil {
		return VerificationProbe{}, err
	}
	defer release()

	verdicts, probeErr := probeCommandsForRun(ctx, engine.deps.Verifier, engine.deps.VerificationCores, plan.RunID, plan.WorkDir, task.Verification, func(index int) string {
		return verificationProbeOutputPath(plan.ArtifactDir, plan.RunID, ordinal, index+1)
	})
	if probeErr != nil {
		var commandErr *commandProbeError
		if errors.As(probeErr, &commandErr) {
			return VerificationProbe{}, fmt.Errorf("probe run %q Task %s command %q: %w", plan.RunID, task.ID, commandErr.command, commandErr.err)
		}
		return VerificationProbe{}, fmt.Errorf("probe run %q Task %s: %w", plan.RunID, task.ID, probeErr)
	}
	probe.Commands = verdicts
	return probe, nil
}

func verificationProbeOutputPath(artifactDir string, runID string, batchNumber int, commandNumber int) string {
	return filepath.Join(artifactDir, "runs", runID, "verification", fmt.Sprintf("batch-%03d-probe-%d.log", batchNumber, commandNumber))
}

func (engine *Engine) publishPreWorkProbeFindings(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int, probe VerificationProbe) error {
	if vacuous := probe.Vacuous(); len(vacuous) > 0 {
		offenders := make([]string, 0, len(vacuous))
		for _, command := range vacuous {
			offenders = append(offenders, fmt.Sprintf("%q", command))
		}
		probedCommands := make([]preWorkProbeCommandPayload, 0, len(probe.Commands))
		for index, result := range probe.Commands {
			verdict := string(runevent.VerificationVerdictFailed)
			if result.Vacuous {
				verdict = string(runevent.VerificationVerdictPassed)
			} else if result.Unknown {
				verdict = "unknown"
			}
			probedCommands = append(probedCommands, preWorkProbeCommandPayload{
				Command:      result.Command,
				Verdict:      verdict,
				ProbeLogPath: verificationProbeOutputPath(plan.ArtifactDir, plan.RunID, ordinal, index+1),
			})
		}
		summary := fmt.Sprintf("Pre-work Verification refused Task %s: commands %s exited zero against the unchanged tree.", task.ID, strings.Join(offenders, ", "))
		payload := map[string]any{
			"attempt":         1,
			"phase":           string(runevent.VerificationPhaseFailed),
			"task":            task.ID,
			"classification":  string(runevent.VerificationClassificationVacuous),
			"commands":        vacuous,
			"probed_commands": probedCommands,
		}
		if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonVerification, summary, payload); err != nil {
			return fmt.Errorf("publish vacuous pre-work Verification event for run %q Task %s: %w", plan.RunID, task.ID, err)
		}
	}

	for _, result := range probe.Commands {
		if !result.Unknown {
			continue
		}
		unknownCause := commandVerdictUnknownCause(result)
		reason := "reason unavailable"
		diagnosticPath := "unavailable"
		if unknownCause != nil {
			if unknownCause.Err != nil && strings.TrimSpace(unknownCause.Err.Error()) != "" {
				reason = unknownCause.Err.Error()
			}
			if strings.TrimSpace(unknownCause.DiagnosticPath) != "" {
				diagnosticPath = unknownCause.DiagnosticPath
			}
		}
		summary := fmt.Sprintf("Pre-work Verification could not observe Task %s command %q.", task.ID, result.Command)
		payload := map[string]any{
			"attempt":         1,
			"phase":           string(runevent.VerificationPhaseFailed),
			"task":            task.ID,
			"classification":  string(runevent.VerificationClassificationUnknown),
			"command":         result.Command,
			"reason":          reason,
			"diagnostic_path": diagnosticPath,
		}
		if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonVerification, summary, payload); err != nil {
			return fmt.Errorf("publish unknown pre-work Verification event for run %q Task %s command %q: %w", plan.RunID, task.ID, result.Command, err)
		}
	}
	return nil
}

func preWorkProbeFailureReason(probe VerificationProbe) string {
	var reasons []string
	if vacuous := probe.Vacuous(); len(vacuous) > 0 {
		quoted := make([]string, 0, len(vacuous))
		for _, command := range vacuous {
			quoted = append(quoted, fmt.Sprintf("%q", command))
		}
		reasons = append(reasons, fmt.Sprintf("Pre-work Verification vacuous: commands %s exited zero against the unchanged tree", strings.Join(quoted, ", ")))
	}
	for _, result := range probe.Commands {
		if result.Unknown {
			reasons = append(reasons, "Pre-work "+verificationUnknownTerminalReason(commandVerdictUnknownCause(result)))
		}
	}
	return terminalReasonLine(strings.Join(reasons, "; "))
}

func commandVerdictUnknownCause(verdict CommandVerdict) *VerificationUnknownError {
	var unknownErr *VerificationUnknownError
	if errors.As(verdict.Cause, &unknownErr) {
		return unknownErr
	}
	return nil
}

func verificationOutputTail(path string, limit int) string {
	if strings.TrimSpace(path) == "" || limit < 1 {
		return ""
	}
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return ""
	}
	start := info.Size() - int64(limit)
	if start < 0 {
		start = 0
	}
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)))
	if err != nil {
		return ""
	}
	excerpt := strings.ToValidUTF8(string(data), "")
	if start > 0 {
		excerpt = "... " + excerpt
	}
	return strings.TrimSpace(excerpt)
}

// runTaskAgent runs the Agent over one Task as a Batch of one, reading the
// task file fresh for the prompt and reloading it afterwards. It returns a
// non-empty failure reason when the Task failed but the cycle should
// continue; the returned error is reserved for Stop Requests and
// infrastructure failures, which halt the cycle.
func (engine *Engine) runTaskAgent(ctx context.Context, plan TaskPlan, task *spec.Task, ordinal int, owner *agentSessionOwner) (string, error) {
	if err := engine.deps.Runs.UpdateRunState(ctx, plan.RunID, store.StateResolvingWithAgent); err != nil {
		return "", fmt.Errorf("update run %q to state %q before Task %s: %w", plan.RunID, store.StateResolvingWithAgent, task.ID, err)
	}
	taskPath := filepath.Join(plan.SpecsRoot, task.File)
	if err := spec.SetStatus(taskPath, spec.StatusInProgress); err != nil {
		return "", fmt.Errorf("set Task %s in_progress before the Agent for run %q: %w", task.ID, plan.RunID, err)
	}
	task.Status = spec.StatusInProgress
	task.StatusNormalized = false
	if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonTask,
		fmt.Sprintf("Task %s started as Batch %03d: %s", task.ID, ordinal, task.Title),
		map[string]any{"task": task.ID, "phase": "started", "batch": ordinal, "status": string(spec.StatusInProgress)},
	); err != nil {
		return "", fmt.Errorf("publish start event for run %q Task %s: %w", plan.RunID, task.ID, err)
	}
	content, err := os.ReadFile(taskPath)
	if err != nil {
		return "", fmt.Errorf("read Task %q file %q before the Agent: %w", task.ID, taskPath, err)
	}
	contextBundle, err := engine.buildTaskContextBundle(ctx, plan, *task)
	if err != nil {
		return "", fmt.Errorf("build Spec Context Bundle for run %q Task %s: %w", plan.RunID, task.ID, err)
	}
	prompt, err := agent.BuildTaskPrompt(agent.TaskPromptRequest{
		SpecSlug:    plan.Spec.Slug,
		TaskID:      task.ID,
		TaskPath:    taskPromptPath(plan, taskPath),
		TaskContent: string(content),
		Context:     contextBundle,
	})
	if err != nil {
		return "", fmt.Errorf("build Task prompt for run %q Task %s: %w", plan.RunID, task.ID, err)
	}
	logPath := agentLogPath(plan.AgentLogs, plan.ArtifactDir, plan.RunID, ordinal)
	fmt.Fprintf(engine.deps.Progress, "Task: %s (Batch %03d) %s\n", task.ID, ordinal, task.Title)
	if logPath != "" {
		fmt.Fprintf(engine.deps.Progress, "Agent log: %s\n", logPath)
	}

	agentCtx, cancelAgent := context.WithCancel(ctx)
	runResult, runErr := engine.runAgentSession(agentCtx, owner, agent.ExecuteRequest{
		Runtime:     plan.Runtime,
		Session:     plan.Session,
		RunID:       plan.RunID,
		Batch:       rounds.Batch{Number: ordinal},
		LogPath:     logPath,
		ArtifactDir: plan.ArtifactDir,
		Prompt:      prompt,
		GitRoot:     plan.WorkDir,
	})
	cancelAgent()
	reloadFailure, reloadErr := reloadAndNormalizeTaskAfterAgent(plan, task, "the Agent")
	if reloadErr != nil {
		return "", fmt.Errorf("normalize Task %s status after the Agent: %w", task.ID, reloadErr)
	}
	if runErr != nil {
		if isStop(ctx, runErr) {
			// The runner already published the stopped status event;
			// Agent-created worktree changes stay untouched.
			return "", fmt.Errorf("run Agent for run %q Task %s: %w", plan.RunID, task.ID, runErr)
		}
		return agentFailureReason(runErr, fmt.Sprintf("Agent failed: %v", runErr)), nil
	}
	if reloadFailure != "" {
		return reloadFailure, nil
	}
	if plan.runBudget.expiredAt(engine.deps.Now()) {
		return "", fmt.Errorf("stop run %q after Agent Task %s: %w", plan.RunID, task.ID, context.DeadlineExceeded)
	}
	if err := ctx.Err(); err != nil {
		if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
			return "", fmt.Errorf("publish stop event for run %q after Agent Task %s: %w", plan.RunID, task.ID, errors.Join(err, publishErr))
		}
		return "", fmt.Errorf("stop run %q after Agent Task %s: %w", plan.RunID, task.ID, err)
	}
	if anomaly := strings.TrimSpace(runResult.TransportAnomaly); anomaly != "" {
		if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonTask,
			fmt.Sprintf("Task %s transport anomaly: %s", task.ID, anomaly),
			map[string]any{"task": task.ID, "phase": "transport_anomaly", "batch": ordinal, "anomaly": anomaly},
		); err != nil {
			return "", fmt.Errorf("publish transport anomaly event for run %q Task %s: %w", plan.RunID, task.ID, err)
		}
	}
	return "", nil
}

// verifyTask runs one Verification attempt for every Task command
// sequentially and verbatim through the Verifier, in WorkDir. An undeclared
// Task stops at its first failure; an independent Task collects deterministic
// failures from every command. A gated graph also runs its Settlement Checks;
// executeTask supplies any required repository Verification command.
// Command failures return a typed outcome for the repair loop; the returned
// error is reserved for Stop Requests and infrastructure failures.
func (engine *Engine) verifyTask(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int, attempt int, retryUsed *bool, beforeSnapshots ...[]string) (verificationAttemptOutcome, error) {
	return engine.verifyTaskWithRepository(ctx, plan, task, ordinal, attempt, retryUsed, "", beforeSnapshots...)
}

func (engine *Engine) verifyTaskWithRepository(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int, attempt int, retryUsed *bool, requiredRepositoryVerification string, beforeSnapshots ...[]string) (verificationAttemptOutcome, error) {
	if retryUsed == nil {
		return verificationAttemptOutcome{}, fmt.Errorf("verify run %q Task %s: temporary retry state is required", plan.RunID, task.ID)
	}
	if !plan.verificationRerun {
		if err := engine.deps.Runs.UpdateRunState(ctx, plan.RunID, store.StateVerifying); err != nil {
			return verificationAttemptOutcome{}, fmt.Errorf("update run %q to state %q before Task %s verification: %w", plan.RunID, store.StateVerifying, task.ID, err)
		}
	}
	request := verificationAttemptRequest{
		RunID:                   plan.RunID,
		WorkDir:                 plan.WorkDir,
		ArtifactDir:             plan.ArtifactDir,
		BatchNumber:             ordinal,
		WorkItem:                task.ID,
		Attempt:                 attempt,
		Mode:                    verificationShared,
		Capacity:                plan.VerificationConcurrency,
		TemporaryRetryAvailable: !*retryUsed,
		Commands:                task.Verification,
		RepositoryCommand:       requiredRepositoryVerification,
		Independent:             task.VerificationMode == spec.VerificationModeIndependent,
		ClassifyFailure: func(ctx context.Context, command string, diagnosticPath string) (verificationFailureMetadata, error) {
			return engine.classifyRepeatedFailure(ctx, plan.RunID, task.ID, command, diagnosticPath)
		},
		Publish: func(ctx context.Context, summary string, payload map[string]any) error {
			if plan.verificationRerun {
				payload["rerun"] = true
			}
			if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonVerification, summary, payload); err != nil {
				return fmt.Errorf("publish verification event for run %q Task %s: %w", plan.RunID, task.ID, err)
			}
			return nil
		},
	}
	var before []string
	if len(beforeSnapshots) > 0 {
		before = beforeSnapshots[0]
	}
	if plan.settlementChecks {
		request.Checks = []verificationCheck{
			engine.specConsistencySettlementCheck(plan),
			engine.authorizationSettlementCheck(plan, task, before),
		}
	}
	request.Checks = append(request.Checks, engine.secretScanSettlementCheck(plan, task, ordinal, attempt, before))
	remaining, deleteErr := undeletedTaskPaths(plan.WorkDir, task)
	if deleteErr != nil || len(remaining) > 0 {
		request.Commands = nil
		request.Checks = []verificationCheck{{
			Label: "settlement check: deletes",
			Run: func(context.Context, string) (string, error) {
				if deleteErr != nil {
					return "", deleteErr
				}
				var diagnostics []string
				for _, path := range remaining {
					diagnostics = append(diagnostics, "deletes: "+path+" still exists")
				}
				return strings.Join(diagnostics, "\n"), nil
			},
		}}
	}
	verification, err := engine.runTaskVerificationRequest(ctx, plan, task, request)
	if err != nil || verification.TemporaryFailure == nil || *retryUsed {
		return verification, err
	}

	*retryUsed = true
	request.Retry = 1
	request.Mode = verificationExclusive
	request.TemporaryRetryAvailable = false
	retry, err := engine.runTaskVerificationRequest(ctx, plan, task, request)
	if err != nil {
		return retry, err
	}
	return retainCollectedVerificationFailures(retry, verification), nil
}

func retainCollectedVerificationFailures(retry verificationAttemptOutcome, initial verificationAttemptOutcome) verificationAttemptOutcome {
	if initial.TemporaryFailure == nil || initial.TemporaryFailure.CommandFailure == nil {
		return retry
	}
	verdicts := make(map[string]struct{}, len(retry.ReachedCommands))
	for _, command := range retry.ReachedCommands {
		verdicts[command] = struct{}{}
	}
	if retry.UnknownCause != nil {
		delete(verdicts, retry.UnknownCause.Command)
	}
	retryTemporaryCommand := ""
	retryEndedTemporarily := false
	if retry.TemporaryFailure != nil && retry.TemporaryFailure.CommandFailure != nil {
		retryEndedTemporarily = true
		retryTemporaryCommand = retry.TemporaryFailure.CommandFailure.Command
		delete(verdicts, retryTemporaryCommand)
	}
	commandFailures := retry.CommandFailures
	if len(commandFailures) == 0 && retry.CommandFailure != nil {
		commandFailures = []verificationAttemptFailure{{
			CommandFailure: retry.CommandFailure,
			Metadata:       verificationFailureMetadata{Repeated: retry.Repeated},
		}}
	}
	merged := make([]verificationAttemptFailure, 0, len(initial.CommandFailures)+len(commandFailures))
	mergedByCommand := make(map[string]int, cap(merged))
	appendFailure := func(failure verificationAttemptFailure) {
		if failure.CommandFailure == nil {
			return
		}
		command := failure.CommandFailure.Command
		if index, ok := mergedByCommand[command]; ok {
			merged[index] = failure
			return
		}
		mergedByCommand[command] = len(merged)
		merged = append(merged, failure)
	}
	for _, failure := range initial.CommandFailures {
		if failure.CommandFailure == nil {
			continue
		}
		if failure.CommandFailure.Command == initial.TemporaryFailure.CommandFailure.Command {
			continue
		}
		if _, replaced := verdicts[failure.CommandFailure.Command]; !replaced {
			appendFailure(failure)
		}
	}
	for _, failure := range commandFailures {
		if retryEndedTemporarily && failure.CommandFailure != nil && failure.CommandFailure.Command == retryTemporaryCommand {
			continue
		}
		appendFailure(failure)
	}
	if len(merged) == 0 {
		return retry
	}
	retry.CommandFailures = merged
	retry.CommandFailure = retry.CommandFailures[0].CommandFailure
	retry.Repeated = retry.CommandFailures[0].Metadata.Repeated
	retry.Failure = verificationAttemptFailureReason(retry.CommandFailures, retry.UnknownCause)
	return retry
}

func (engine *Engine) classifyRepeatedFailure(ctx context.Context, runID string, workItem string, command string, diagnosticPath string) (verificationFailureMetadata, error) {
	diagnostic, err := os.ReadFile(diagnosticPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return verificationFailureMetadata{}, fmt.Errorf("read Verification diagnostic %q for repeated-failure classification: %w", diagnosticPath, err)
	}
	metadata := verificationFailureMetadata{Signature: DiagnosticSignature(command, diagnostic)}
	journal, ok := engine.deps.Runs.(runEventJournal)
	if !ok {
		return metadata, nil
	}

	currentRun, found, err := journal.Run(ctx, runID)
	if err != nil {
		return verificationFailureMetadata{}, fmt.Errorf("read current Run %q for repeated-failure classification: %w", runID, err)
	}
	if !found {
		return verificationFailureMetadata{}, fmt.Errorf("read current Run %q for repeated-failure classification: Run not found", runID)
	}
	runs, err := journal.ListRuns(ctx, store.ListRunsQuery{GitRoot: currentRun.GitRoot, States: store.StatesAll})
	if err != nil {
		return verificationFailureMetadata{}, fmt.Errorf("list earlier Runs for repeated-failure classification: %w", err)
	}
	for _, earlierRun := range runs {
		if earlierRun.ID == currentRun.ID || earlierRun.Kind != store.KindImplement || earlierRun.SpecSlug != currentRun.SpecSlug {
			continue
		}
		repeated, err := matchingRepeatedFailure(ctx, journal, earlierRun.ID, workItem, metadata.Signature)
		if err != nil {
			return verificationFailureMetadata{}, err
		}
		if repeated != nil {
			metadata.Repeated = repeated
			return metadata, nil
		}
	}
	return metadata, nil
}

func matchingRepeatedFailure(ctx context.Context, journal runEventJournal, runID string, workItem string, signature string) (*runevent.RepeatedFailure, error) {
	var matched *runevent.RepeatedFailure
	var cursor int64
	for {
		events, err := journal.RunEventsAfter(ctx, runID, cursor, repeatedFailureJournalPageSize)
		if err != nil {
			return nil, fmt.Errorf("read earlier Verification failures for Run %q Work Item %s: %w", runID, workItem, err)
		}
		for _, entry := range events {
			cursor = entry.Cursor
			event := entry.Event
			if event.Kind != runevent.KindDaemonVerification || event.ReviewIssue != workItem {
				continue
			}
			var payload struct {
				Attempt             int    `json:"attempt"`
				Phase               string `json:"phase"`
				DiagnosticSignature string `json:"diagnostic_signature"`
			}
			if err := json.Unmarshal(event.Payload, &payload); err != nil {
				return nil, fmt.Errorf("decode earlier Verification failure for Run %q Work Item %s: %w", runID, workItem, err)
			}
			if payload.Phase != string(runevent.VerificationPhaseFailed) || payload.Attempt < 1 || payload.DiagnosticSignature != signature {
				continue
			}
			matched = &runevent.RepeatedFailure{
				Signature: signature,
				RunID:     runID,
				Attempt:   payload.Attempt,
			}
		}
		if len(events) < repeatedFailureJournalPageSize {
			return matched, nil
		}
	}
}

func (engine *Engine) runTaskVerificationRequest(ctx context.Context, plan TaskPlan, task spec.Task, request verificationAttemptRequest) (verificationAttemptOutcome, error) {
	if err := request.Publish(ctx,
		request.summary(runevent.VerificationPhaseWaiting, ""),
		request.payload(runevent.VerificationPhaseWaiting, ""),
	); err != nil {
		return verificationAttemptOutcome{}, err
	}
	if plan.verificationGate == nil {
		return verificationAttemptOutcome{}, fmt.Errorf("verify run %q Task %s: Verification gate is required", plan.RunID, task.ID)
	}
	release, err := engine.acquireVerificationCapacity(ctx, plan, task, request)
	if err != nil {
		return verificationAttemptOutcome{}, err
	}
	verification, err := engine.runVerificationAttempt(ctx, request)
	release()
	if err != nil {
		if isStop(ctx, err) {
			// A Stop Request during verification keeps the Agent's task
			// status untouched; the run ends Stopped, not failed.
			return verificationAttemptOutcome{}, fmt.Errorf("verify run %q Task %s: %w", plan.RunID, task.ID, err)
		}
		return verificationAttemptOutcome{}, fmt.Errorf("verify run %q Task %s: %w", plan.RunID, task.ID, err)
	}
	return verification, nil
}

// acquireVerificationCapacity puts one Verification attempt through the
// Run's capacity gate, then its optional machine gate. An attempt that owns
// Run capacity immediately is
// in-flight work and proceeds. An attempt that has to queue has started no
// child command, so from that moment a public Stop Request ends the wait,
// starts nothing, and leaves the Task resumable instead of settling it
// (PRD US8, Core Feature 9). A Stop Request is durable Run-store state a
// separate process writes, so the queue reads that state; context
// cancellation alone never observes it.
func (engine *Engine) acquireVerificationCapacity(ctx context.Context, plan TaskPlan, task spec.Task, request verificationAttemptRequest) (func(), error) {
	releaseRun, err := engine.acquireRunVerificationCapacity(ctx, plan, task, request)
	if err != nil {
		return nil, err
	}
	if engine.deps.MachineVerification == nil {
		return releaseRun, nil
	}
	releaseMachine, err := engine.acquireMachineVerificationCapacity(ctx, plan, task, request)
	if err != nil {
		releaseRun()
		return nil, err
	}
	release := func() {
		releaseMachine()
		releaseRun()
	}
	// Re-check after both grants: cancellation or a Stop Request can race
	// either acquisition. No child may cross this dequeue boundary.
	if err := ctx.Err(); err != nil {
		release()
		return nil, fmt.Errorf("acquire Machine Verification Capacity for run %q Task %s attempt %d retry %d: %w", plan.RunID, task.ID, request.Attempt, request.Retry, err)
	}
	if err := engine.stopTaskCycleIfRequested(ctx, plan, request.BatchNumber); err != nil {
		release()
		return nil, fmt.Errorf("stop run %q before Task %s Verification attempt %d retry %d: %w", plan.RunID, task.ID, request.Attempt, request.Retry, err)
	}
	return release, nil
}

func (engine *Engine) acquireMachineVerificationCapacity(ctx context.Context, plan TaskPlan, task spec.Task, request verificationAttemptRequest) (func(), error) {
	step := request.Step
	if step == "" {
		step = fmt.Sprintf("Task %s Verification %s", task.ID, request.identity())
	}
	waitCtx, cancelWait := context.WithCancel(ctx)
	defer cancelWait()
	waitCtx, finishWait := engine.watchStopRequest(waitCtx, plan.RunID)
	var resume func(time.Time)
	var waitedAt time.Time
	var waitErr error
	release, err := engine.deps.MachineVerification.Acquire(waitCtx, store.MachineVerificationHolder{
		Kind: store.MachineVerificationHolderRun, RunID: plan.RunID, SpecSlug: plan.Spec.Slug, Step: step,
	}, func(wait store.MachineVerificationWait) {
		if resume != nil {
			return
		}
		waitedAt = engine.deps.Now()
		resume = plan.runBudget.pause(waitedAt)
		holders := make([]string, 0, len(wait.Holding))
		for _, entry := range wait.Holding {
			holders = append(holders, store.DescribeMachineVerificationHolder(entry.Holder)+", "+entry.Holder.Step)
		}
		summary := fmt.Sprintf("%s waits for the Machine Verification Capacity: %d of %d held by %s.", step, len(wait.Holding), wait.Capacity, strings.Join(holders, "; "))
		waitErr = engine.publishDaemonEvent(waitCtx, plan.RunID, request.BatchNumber, runevent.KindDaemonStatus, summary, map[string]any{
			"machine_verification": "waiting", "step": step, "capacity": wait.Capacity,
			"held": len(wait.Holding), "waiting_ahead": len(wait.Ahead), "holders": holders,
		})
		if waitErr == nil {
			if _, writeErr := fmt.Fprintln(engine.deps.Progress, summary); writeErr != nil {
				waitErr = fmt.Errorf("write Machine Verification Capacity wait progress: %w", writeErr)
			}
		}
		if waitErr != nil {
			cancelWait()
		}
	})
	stopped := finishWait()
	if resume != nil {
		now := engine.deps.Now()
		resume(now)
		if err == nil && waitErr == nil && !stopped && ctx.Err() == nil {
			seconds := now.Sub(waitedAt).Seconds()
			waitErr = engine.publishDaemonEvent(ctx, plan.RunID, request.BatchNumber, runevent.KindDaemonStatus,
				fmt.Sprintf("%s took the Machine Verification Capacity after waiting %gs.", step, seconds),
				map[string]any{"machine_verification": "acquired", "step": step, "waited_seconds": seconds})
		}
	}
	if stopped || err != nil || waitErr != nil {
		if release != nil {
			release()
		}
		if stopped {
			return nil, engine.stopQueuedVerification(ctx, plan, task, request)
		}
		return nil, fmt.Errorf("acquire Machine Verification Capacity for run %q Task %s attempt %d retry %d: %w", plan.RunID, task.ID, request.Attempt, request.Retry, errors.Join(err, waitErr))
	}
	return release, nil
}

func (engine *Engine) acquireRunVerificationCapacity(ctx context.Context, plan TaskPlan, task spec.Task, request verificationAttemptRequest) (func(), error) {
	if release, acquired := plan.verificationGate.TryAcquire(request.Mode); acquired {
		if err := ctx.Err(); err != nil {
			release()
			return nil, fmt.Errorf("acquire Verification Capacity for run %q Task %s attempt %d retry %d: %w", plan.RunID, task.ID, request.Attempt, request.Retry, err)
		}
		return release, nil
	}
	waitCtx, cancelWait := context.WithCancel(ctx)
	waitCtx, finishWait := engine.watchStopRequest(waitCtx, plan.RunID)
	release, err := plan.verificationGate.Acquire(waitCtx, request.Mode)
	stopped := finishWait()
	cancelWait()
	if err != nil {
		if stopped {
			return nil, engine.stopQueuedVerification(ctx, plan, task, request)
		}
		return nil, fmt.Errorf("acquire Verification Capacity for run %q Task %s attempt %d retry %d: %w", plan.RunID, task.ID, request.Attempt, request.Retry, err)
	}
	// Dequeue boundary: capacity can be granted in the same instant the
	// context is cancelled, because Acquire selects between the capacity
	// signal and the done channel and either may win when both are ready. A
	// cancelled Run is tearing down, so it must start no further child
	// command — the same reason the Stop Request is re-read just below.
	if err := ctx.Err(); err != nil {
		release()
		return nil, fmt.Errorf("acquire Verification Capacity for run %q Task %s attempt %d retry %d: %w", plan.RunID, task.ID, request.Attempt, request.Retry, err)
	}
	// Dequeue boundary: capacity can be granted in the same instant the
	// Stop Request lands, so re-read the flag before any child starts.
	if stopErr := engine.stopTaskCycleIfRequested(ctx, plan, request.BatchNumber); stopErr != nil {
		release()
		return nil, fmt.Errorf("stop run %q before Task %s Verification attempt %d retry %d: %w", plan.RunID, task.ID, request.Attempt, request.Retry, stopErr)
	}
	return release, nil
}

func (engine *Engine) stopQueuedVerification(ctx context.Context, plan TaskPlan, task spec.Task, request verificationAttemptRequest) error {
	if err := engine.publishStop(ctx, plan.RunID, request.BatchNumber); err != nil {
		return fmt.Errorf("publish stop event for run %q while Task %s waited for Verification Capacity: %w", plan.RunID, task.ID, errors.Join(ErrStopRequested, err))
	}
	return fmt.Errorf("stop run %q while Task %s waited for Verification Capacity: %w", plan.RunID, task.ID, ErrStopRequested)
}

func (engine *Engine) repairTaskVerification(ctx context.Context, plan TaskPlan, task *spec.Task, ordinal int, first verificationAttemptOutcome, owner *agentSessionOwner) (string, error) {
	if first.CommandFailure == nil {
		return first.Failure, nil
	}
	if err := ctx.Err(); err != nil {
		if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
			return "", fmt.Errorf("publish stop event for run %q before Task %s Verification Feedback: %w", plan.RunID, task.ID, errors.Join(err, publishErr))
		}
		return "", fmt.Errorf("stop run %q before Task %s Verification Feedback: %w", plan.RunID, task.ID, err)
	}
	if err := engine.stopTaskCycleIfRequested(ctx, plan, ordinal); err != nil {
		return "", fmt.Errorf("stop run %q before Task %s Verification Feedback: %w", plan.RunID, task.ID, err)
	}
	if err := engine.deps.Runs.UpdateRunState(ctx, plan.RunID, store.StateResolvingWithAgent); err != nil {
		return "", fmt.Errorf("update run %q to state %q before Task %s Verification Feedback: %w", plan.RunID, store.StateResolvingWithAgent, task.ID, err)
	}
	// The Task leaves the Verification gate and goes back to the Agent;
	// consumers derive per-Task truth from this event, not from the
	// aggregate Run state, which another Task may already have moved on.
	if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonTask,
		fmt.Sprintf("Task %s returned to the Agent for Verification Feedback.", task.ID),
		map[string]any{"task": task.ID, "phase": "verification_feedback", "batch": ordinal, "status": string(spec.StatusInProgress)},
	); err != nil {
		return "", fmt.Errorf("publish Verification Feedback event for run %q Task %s: %w", plan.RunID, task.ID, err)
	}
	commandFailures := first.CommandFailures
	if len(commandFailures) == 0 {
		commandFailures = []verificationAttemptFailure{{
			CommandFailure: first.CommandFailure,
			Metadata:       verificationFailureMetadata{Repeated: first.Repeated},
		}}
	}
	feedbackFailures := make([]agent.VerificationFailureFeedback, 0, len(commandFailures))
	for _, failure := range commandFailures {
		if failure.CommandFailure == nil {
			continue
		}
		origin := ""
		for _, command := range task.Verification {
			if command == failure.CommandFailure.Command {
				origin = "declared Verification"
				break
			}
		}
		if origin == "" && failure.CommandFailure.Command == strings.TrimSpace(plan.RepositoryVerification) {
			origin = "repository Verification"
		}
		feedbackFailures = append(feedbackFailures, agent.VerificationFailureFeedback{
			Origin:          origin,
			Command:         failure.CommandFailure.Command,
			DiagnosticPath:  failure.CommandFailure.OutputPath,
			Failure:         fmt.Sprintf("verification failed: %v", failure.CommandFailure),
			DiagnosticEmpty: diagnosticArtifactEmpty(failure.CommandFailure.OutputPath),
			Repeated:        failure.Metadata.Repeated,
		})
	}
	prompt, err := agent.BuildVerificationRepairPrompt(task.ID, agent.VerificationFeedback{
		Failures:    feedbackFailures,
		Attempt:     1,
		TaskHandoff: true,
	})
	if err != nil {
		return "", fmt.Errorf("build Verification Feedback prompt for run %q Task %s: %w", plan.RunID, task.ID, err)
	}
	if owner != nil && owner.isLightActive() && !owner.escalated {
		model := owner.activeRuntime.Model
		if err := owner.escalate(ctx); err != nil {
			return "", err
		}
		summary := fmt.Sprintf("Task %s escalates from the light tier to its %s profile after Verification failed.", task.ID, owner.scope.Category)
		fmt.Fprintln(engine.deps.Progress, summary)
		commands := make([]string, 0, len(feedbackFailures))
		for _, failure := range feedbackFailures {
			commands = append(commands, failure.Command)
		}
		if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonTask, summary,
			map[string]any{"task": task.ID, "phase": "light_tier_escalated", "model": model, "failed_commands": commands}); err != nil {
			return "", err
		}
		prompt = owner.taskPrompt + "\nThe working tree holds another model's attempt. Keep its changes and repair the Verification failures below.\n" + prompt
	}
	logPath := agentLogPath(plan.AgentLogs, plan.ArtifactDir, plan.RunID, ordinal)
	fmt.Fprintf(engine.deps.Progress, "Verification Feedback: Task %s (Batch %03d)\n", task.ID, ordinal)
	if logPath != "" {
		fmt.Fprintf(engine.deps.Progress, "Agent log: %s\n", logPath)
	}
	agentCtx, cancelAgent := context.WithCancel(ctx)
	runResult, runErr := engine.runAgentSession(agentCtx, owner, agent.ExecuteRequest{
		UsageStage:  "repair",
		Runtime:     plan.Runtime,
		Session:     plan.Session,
		RunID:       plan.RunID,
		Batch:       rounds.Batch{Number: ordinal},
		LogPath:     logPath,
		ArtifactDir: plan.ArtifactDir,
		Prompt:      prompt,
		GitRoot:     plan.WorkDir,
	})
	cancelAgent()
	reloadFailure, reloadErr := reloadAndNormalizeTaskAfterAgent(plan, task, "Verification Feedback")
	if reloadErr != nil {
		return "", fmt.Errorf("normalize Task %s status after Verification Feedback: %w", task.ID, reloadErr)
	}
	if runErr != nil {
		if isStop(ctx, runErr) {
			return "", fmt.Errorf("run Verification Feedback Agent for run %q Task %s: %w", plan.RunID, task.ID, runErr)
		}
		return agentFailureReason(runErr, fmt.Sprintf("Agent failed: %v", runErr)), nil
	}
	if reloadFailure != "" {
		return reloadFailure, nil
	}
	if plan.runBudget.expiredAt(engine.deps.Now()) {
		return "", fmt.Errorf("stop run %q after Task %s Verification Feedback: %w", plan.RunID, task.ID, context.DeadlineExceeded)
	}
	if err := ctx.Err(); err != nil {
		if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
			return "", fmt.Errorf("publish stop event for run %q after Task %s Verification Feedback: %w", plan.RunID, task.ID, errors.Join(err, publishErr))
		}
		return "", fmt.Errorf("stop run %q after Task %s Verification Feedback: %w", plan.RunID, task.ID, err)
	}
	if anomaly := strings.TrimSpace(runResult.TransportAnomaly); anomaly != "" {
		if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonTask,
			fmt.Sprintf("Task %s Verification Feedback transport anomaly: %s", task.ID, anomaly),
			map[string]any{"task": task.ID, "phase": "verification_feedback_transport_anomaly", "batch": ordinal, "anomaly": anomaly},
		); err != nil {
			return "", fmt.Errorf("publish Verification Feedback transport anomaly event for run %q Task %s: %w", plan.RunID, task.ID, err)
		}
	}
	return "", nil
}

func reloadAndNormalizeTaskAfterAgent(plan TaskPlan, task *spec.Task, turn string) (string, error) {
	if err := spec.ReloadTask(plan.SpecsRoot, task); err != nil {
		return fmt.Sprintf("reload task file after %s: %v", turn, err), nil
	}
	if task.Status == spec.StatusInProgress && !task.StatusNormalized {
		return "", nil
	}
	taskPath := filepath.Join(plan.SpecsRoot, task.File)
	if err := spec.SetStatus(taskPath, spec.StatusInProgress); err != nil {
		return "", err
	}
	task.Status = spec.StatusInProgress
	task.StatusNormalized = false
	return "", nil
}

// settleTask writes the Daemon-owned final status and journals the settlement
// (ADR 0014, ADR 0057). Callers pass
// completed only after every Verification command passed, so completed is
// never settled without passing verification.
// taskSettlementDetail carries what only the Task's own execution measured.
type taskSettlementDetail struct {
	verificationFailed bool
	keptWork           *bool
	workDigest         string
}

func (engine *Engine) settleTask(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int, status spec.Status, reason string, details ...taskSettlementDetail) error {
	content, err := os.ReadFile(filepath.Join(plan.SpecsRoot, task.File))
	if err != nil {
		return fmt.Errorf("read Task %s decisions for run %q: %w", task.ID, plan.RunID, err)
	}
	questions := spec.DecisionsNeeded(string(content))
	if task.Status != status {
		taskPath := filepath.Join(plan.SpecsRoot, task.File)
		if err := spec.SetStatus(taskPath, status); err != nil {
			return fmt.Errorf("settle Task %s status %q for run %q: %w", task.ID, status, plan.RunID, err)
		}
	}
	payload := map[string]any{"task": task.ID, "phase": "settled", "status": string(status)}
	if status == spec.StatusFailed && len(details) > 0 {
		if details[0].verificationFailed {
			payload["failure_kind"] = "verification"
			payload["work_digest"] = details[0].workDigest
		}
		if details[0].keptWork != nil {
			payload["kept_work"] = *details[0].keptWork
		}
	}
	if len(questions) > 0 {
		payload["decisions_needed"] = questions
	}
	summary := fmt.Sprintf("Task %s settled %s.", task.ID, status)
	if reason != "" {
		payload["reason"] = reason
		summary = fmt.Sprintf("Task %s settled %s: %s", task.ID, status, reason)
	}
	if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonTask, summary, payload); err != nil {
		return fmt.Errorf("publish settlement event for run %q Task %s: %w", plan.RunID, task.ID, err)
	}
	for _, question := range questions {
		if _, err := fmt.Fprintf(engine.deps.Progress, "Task %s needs a decision: %s\n", task.ID, question); err != nil {
			return fmt.Errorf("write Task %s decision progress: %w", task.ID, err)
		}
	}
	return nil
}

type taskCommitPreparation struct {
	stageable        []string
	dropped          []DroppedStagePath
	recorded         []string
	noOpShape        string
	governedMutation bool
}

// prepareTaskCommit resolves the exact mutation before settlement so a
// Governed Path can require authority without withholding ordinary work.
func (engine *Engine) prepareTaskCommit(ctx context.Context, plan TaskPlan, task spec.Task, before []string) (taskCommitPreparation, error) {
	after, err := engine.deps.Worktree.Snapshot(ctx, plan.WorkDir)
	if err != nil {
		return taskCommitPreparation{}, err
	}
	changed := ensureCommitPath(diffSnapshots(before, after), artifactCommitPath(plan, filepath.Join(plan.SpecsRoot, task.File)))
	var projectConfigDrops []DroppedStagePath
	if !authorizationBoundsProjectConfig(plan.Authorization) {
		changed, projectConfigDrops = dropProjectConfigFromCommit(plan.WorkDir, changed, projectConfigOutsideAuthorizationReason, true)
	}
	changed, err = expandUntrackedCommitDirectories(ctx, plan.WorkDir, changed)
	if err != nil {
		return taskCommitPreparation{}, err
	}
	stageable, dropped := filterStageablePaths(ctx, plan.WorkDir, changed, authorizedExecutables(plan.Authorization))
	dropped = append(projectConfigDrops, dropped...)
	var recorded []string
	if task.Type != spec.TaskTypeQA {
		recorded = spec.UndeclaredTaskPaths(
			task,
			artifactCommitPath(plan, filepath.Join(plan.SpecsRoot, task.File)),
			stageable,
			speccheck.GovernedPath,
		)
	}
	return taskCommitPreparation{
		stageable:        stageable,
		dropped:          dropped,
		recorded:         recorded,
		noOpShape:        taskNoOpCommitShape(plan, stageable),
		governedMutation: HasGovernedSnapshotMutation(before, after),
	}, nil
}

// expandUntrackedCommitDirectories replaces each untracked directory entry
// from porcelain status with the files Git will stage from that directory.
// Tracked removals stay as paths even though they no longer exist on disk.
func expandUntrackedCommitDirectories(ctx context.Context, workDir string, paths []string) ([]string, error) {
	expanded := make([]string, 0, len(paths))
	for _, path := range paths {
		info, err := os.Stat(filepath.Join(workDir, filepath.FromSlash(path)))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("inspect Task commit path %q: %w", path, err)
		}
		if err != nil || !info.IsDir() {
			expanded = append(expanded, path)
			continue
		}
		output, err := runGitOutput(ctx, workDir, "ls-files", "--others", "--exclude-standard", "-z", "--", path)
		if err != nil {
			return nil, fmt.Errorf("expand untracked Task commit directory %q: %w", path, err)
		}
		for _, file := range strings.Split(output, "\x00") {
			if file != "" {
				expanded = append(expanded, file)
			}
		}
	}
	return expanded, nil
}

// HasGovernedSnapshotMutation reports whether a Governed Path appears in only
// one of two snapshots. Comparing the sets in both directions classifies a
// removed or renamed source without interpreting Git's rename records.
func HasGovernedSnapshotMutation(before, after []string) bool {
	beforeSet := make(map[string]struct{}, len(before))
	for _, path := range before {
		beforeSet[path] = struct{}{}
	}
	afterSet := make(map[string]struct{}, len(after))
	for _, path := range after {
		afterSet[path] = struct{}{}
		if _, present := beforeSet[path]; !present && speccheck.GovernedPath(path) {
			return true
		}
	}
	for _, path := range before {
		if _, present := afterSet[path]; !present && speccheck.GovernedPath(path) {
			return true
		}
	}
	return false
}

// commitTask creates the prepared Task commit, including the task file so the
// settled status and Result section ride with the code changes (ADR 0013).
func (engine *Engine) commitTask(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int, preparation taskCommitPreparation) error {
	if err := ctx.Err(); err != nil {
		if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
			return fmt.Errorf("publish stop event for run %q before Task %s commit: %w", plan.RunID, task.ID, errors.Join(err, publishErr))
		}
		return fmt.Errorf("stop run %q before Task %s commit: %w", plan.RunID, task.ID, err)
	}
	for _, drop := range preparation.dropped {
		if err := engine.publishDroppedStagePath(ctx, plan.RunID, ordinal, task.ID, "task file", drop); err != nil {
			return err
		}
	}
	if len(preparation.stageable) == 0 {
		return engine.publishNoOpTaskCommitWarning(ctx, plan, task.ID, ordinal, preparation.noOpShape)
	}
	taskPath := filepath.Join(plan.SpecsRoot, task.File)
	if err := spec.RecordTaskPaths(taskPath, preparation.recorded); err != nil {
		return fmt.Errorf("record paths for run %q Task %s: %w", plan.RunID, task.ID, err)
	}
	message := TaskCommitMessage(plan.Spec.Slug, task)
	if err := engine.deps.Committer.Commit(ctx, CommitRequest{
		WorkDir: plan.WorkDir,
		Message: message,
		Paths:   preparation.stageable,
	}); err != nil {
		var refusal *HookRefusalError
		if errors.As(err, &refusal) {
			return engine.recordHookRefusal(ctx, plan, task, ordinal, refusal, err)
		}
		return err
	}
	subject, _, _ := strings.Cut(message, "\n")
	fmt.Fprintf(engine.deps.Progress, "Task commit created: %s\n", subject)
	payload := map[string]any{"decision": "created", "task": task.ID, "paths": len(preparation.stageable)}
	if len(preparation.recorded) > 0 {
		payload["recorded_paths"] = preparation.recorded
	}
	if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonCommit,
		fmt.Sprintf("Task commit created: %s", subject),
		payload,
	); err != nil {
		return fmt.Errorf("publish commit event for run %q Task %s: %w", plan.RunID, task.ID, err)
	}
	if preparation.noOpShape != "" {
		return engine.publishNoOpTaskCommitWarning(ctx, plan, task.ID, ordinal, preparation.noOpShape)
	}
	return nil
}

// recordHookRefusal journals a Task commit the repository's commit hook
// refused. The Daemon is the verification authority (ADR 0014) and the Task
// already settled completed before this boundary, so the refusal neither
// reclassifies the Task nor discards its work: the changes stay staged in
// the surface that produced them and the Run names the recovery command.
func (engine *Engine) recordHookRefusal(ctx context.Context, plan TaskPlan, task spec.Task, ordinal int, refusal *HookRefusalError, err error) error {
	hook := refusal.HookName()
	output := hookOutputExcerpt(refusal.Output, hookRefusalOutputMax)
	if output == "" {
		output = "unavailable"
	}
	recovery := fmt.Sprintf("roundfix settle --spec %s --task %s", plan.Spec.Slug, task.ID)
	if _, writeErr := fmt.Fprintf(engine.deps.Progress,
		"roundfix: run %s Task %s: the repository %s hook refused the commit (exit status %d): %s\nTask %s stays completed with its verified changes staged in %s; recover with: %s\n",
		plan.RunID, task.ID, hook, refusal.ExitCode, output,
		task.ID, plan.WorkDir, recovery,
	); writeErr != nil {
		return fmt.Errorf("write hook refusal for run %q Task %s: %w", plan.RunID, task.ID, writeErr)
	}
	summary := fmt.Sprintf("Task %s commit refused by the repository %s hook; Task stays completed with changes staged.", task.ID, hook)
	payload := map[string]any{
		"decision":       "refused",
		"classification": hookRefusedClassification,
		"task":           task.ID,
		"status":         string(spec.StatusCompleted),
		"hook":           hook,
		"exit_code":      refusal.ExitCode,
		"output":         output,
		"surface":        plan.WorkDir,
		"recovery":       recovery,
	}
	if publishErr := engine.publishTaskEvent(ctx, plan.RunID, ordinal, task.ID, runevent.KindDaemonCommit, summary, payload); publishErr != nil {
		return fmt.Errorf("publish hook refusal event for run %q Task %s: %w", plan.RunID, task.ID, publishErr)
	}
	return fmt.Errorf("commit Task %s for run %q: %w", task.ID, plan.RunID, err)
}

func taskNoOpCommitShape(plan TaskPlan, stageable []string) string {
	if len(stageable) == 0 {
		return taskNoOpShapeEmptyStageable
	}
	if allStageablePathsInSpecRoot(plan, stageable) {
		return taskNoOpShapeSpecRootOnly
	}
	return ""
}

func allStageablePathsInSpecRoot(plan TaskPlan, stageable []string) bool {
	specRoot, ok := specRootStagePath(plan)
	if !ok {
		return false
	}
	for _, path := range stageable {
		if !pathInStageRoot(path, specRoot) {
			return false
		}
	}
	return true
}

func specRootStagePath(plan TaskPlan) (string, bool) {
	specsRoot := filepath.Clean(plan.SpecsRoot)
	if filepath.IsAbs(specsRoot) {
		relative, err := filepath.Rel(plan.WorkDir, specsRoot)
		if err != nil || !pathStaysInside(relative) {
			return "", false
		}
		return filepath.Clean(relative), true
	}
	if !pathStaysInside(specsRoot) {
		return "", false
	}
	return specsRoot, true
}

func pathInStageRoot(path string, root string) bool {
	cleanPath := filepath.Clean(path)
	cleanRoot := filepath.Clean(root)
	if cleanRoot == "." {
		return true
	}
	return cleanPath == cleanRoot || strings.HasPrefix(cleanPath, cleanRoot+string(filepath.Separator))
}

func (engine *Engine) publishNoOpTaskCommitWarning(ctx context.Context, plan TaskPlan, taskID string, ordinal int, shape string) error {
	if shape == "" {
		return nil
	}
	warning := fmt.Sprintf("roundfix: warning: Task %s completed with no changes outside the Spec Root (%s)\n", taskID, shape)
	if _, err := fmt.Fprint(engine.deps.Progress, warning); err != nil {
		return fmt.Errorf("write no-op Task commit warning for run %q Task %s: %w", plan.RunID, taskID, err)
	}
	summary := fmt.Sprintf("Task %s completed with no changes outside the Spec Root (%s).", taskID, shape)
	payload := map[string]any{
		"decision": "warning",
		"warning":  "no_op_task_commit",
		"task":     taskID,
		"shape":    shape,
	}
	if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, taskID, runevent.KindDaemonCommit, summary, payload); err != nil {
		return fmt.Errorf("publish no-op Task commit warning for run %q Task %s: %w", plan.RunID, taskID, err)
	}
	return nil
}

// DroppedStagePath records a path omitted from a commit request because Git
// cannot safely match it from the worktree and index.
type DroppedStagePath struct {
	Path   string
	Reason string
	Mode   string
	Lost   bool
}

const (
	executableStagePathReason                 = "executable file"
	absentStagePathReason                     = "absent from worktree and index"
	projectConfigPath                         = ".roundfixrc.yml"
	projectConfigOutsideAuthorizationReason   = "Project Config outside the Spec's authorization"
	projectConfigNonTaskCommitExclusionReason = "Project Config is never committed by a Batch or QA Report commit"
)

func authorizationBoundsProjectConfig(resolution spec.AuthorizationResolution) bool {
	if resolution.Outcome != spec.AuthorizationGranted {
		return false
	}
	for _, path := range resolution.Record.Paths {
		if path == projectConfigPath {
			return true
		}
	}
	return false
}

func dropProjectConfigFromCommit(workDir string, paths []string, reason string, lost bool) ([]string, []DroppedStagePath) {
	kept, found := pathsWithoutProjectConfig(workDir, paths)
	if !found {
		return paths, nil
	}
	return kept, []DroppedStagePath{{
		Path:   projectConfigPath,
		Reason: reason,
		Lost:   lost,
	}}
}

func pathsWithoutProjectConfig(workDir string, paths []string) ([]string, bool) {
	kept := make([]string, 0, len(paths))
	found := false
	for _, path := range paths {
		stagePath, inside := stagePathInWorktree(workDir, path)
		if inside && stagePath == projectConfigPath {
			found = true
			continue
		}
		kept = append(kept, path)
	}
	return kept, found
}

// FilterStageablePaths keeps only repository-relative paths Git can match
// without crossing symlinks or staging untracked executable files. It reports
// every omitted path with the reason.
func FilterStageablePaths(ctx context.Context, workDir string, paths []string) ([]string, []DroppedStagePath) {
	return filterStageablePaths(ctx, workDir, paths, nil)
}

// UnauthorizedExecutables reports executable files the Task stage filter refuses
// under the resolved Spec authorization. Other stage-filter drops are omitted.
func UnauthorizedExecutables(ctx context.Context, workDir string, paths []string, resolution spec.AuthorizationResolution) []DroppedStagePath {
	_, dropped := filterStageablePaths(ctx, workDir, paths, authorizedExecutables(resolution))
	var executables []DroppedStagePath
	for _, drop := range dropped {
		if drop.Reason == executableStagePathReason {
			executables = append(executables, drop)
		}
	}
	return executables
}

func authorizedExecutables(resolution spec.AuthorizationResolution) map[string]bool {
	if resolution.Outcome != spec.AuthorizationGranted {
		return nil
	}
	executables := make(map[string]bool, len(resolution.Record.Executables))
	for _, path := range resolution.Record.Executables {
		executables[path] = true
	}
	return executables
}

func filterStageablePaths(ctx context.Context, workDir string, paths []string, executables map[string]bool) ([]string, []DroppedStagePath) {
	kept := make([]string, 0, len(paths))
	seen := make(map[string]bool, len(paths))
	var dropped []DroppedStagePath
	for _, path := range paths {
		stagePath, ok := stagePathInWorktree(workDir, path)
		if !ok {
			dropped = append(dropped, DroppedStagePath{Path: filepath.Clean(path), Reason: "external to repository"})
			continue
		}
		if pathCrossesSymlink(workDir, stagePath) {
			dropped = append(dropped, DroppedStagePath{Path: stagePath, Reason: "crosses a symbolic link", Lost: true})
			continue
		}
		if pathTrackedInIndex(ctx, workDir, stagePath) {
			if !seen[stagePath] {
				kept = append(kept, stagePath)
				seen[stagePath] = true
			}
			continue
		}
		if mode, executable := executableRegularFileMode(workDir, stagePath); executable && !executables[filepath.ToSlash(stagePath)] {
			dropped = append(dropped, DroppedStagePath{Path: stagePath, Reason: executableStagePathReason, Mode: mode, Lost: true})
			continue
		}
		if pathAbsentFromWorktreeAndIndex(ctx, workDir, stagePath) {
			dropped = append(dropped, DroppedStagePath{Path: stagePath, Reason: absentStagePathReason})
			continue
		}
		if !seen[stagePath] {
			kept = append(kept, stagePath)
			seen[stagePath] = true
		}
	}
	sort.Strings(kept)
	return kept, dropped
}

func lostStagePathsFailureReason(paths []DroppedStagePath) string {
	details := make([]string, 0, len(paths))
	for _, path := range paths {
		details = append(details, fmt.Sprintf("%s (%s)", path.Path, path.Reason))
	}
	sort.Strings(details)
	return "Task commit lost output: " + strings.Join(details, ", ")
}

func (engine *Engine) publishDroppedStagePaths(ctx context.Context, runID string, ordinal int, taskID string, artifactLabel string, paths []DroppedStagePath) error {
	for _, drop := range paths {
		if err := engine.publishDroppedStagePath(ctx, runID, ordinal, taskID, artifactLabel, drop); err != nil {
			return err
		}
	}
	return nil
}

func stagePathInWorktree(workDir string, path string) (string, bool) {
	clean := filepath.Clean(path)
	if filepath.IsAbs(clean) {
		relative, err := filepath.Rel(workDir, clean)
		if err != nil || !pathStaysInside(relative) {
			return "", false
		}
		return filepath.Clean(relative), true
	}
	if !pathStaysInside(clean) {
		return "", false
	}
	return clean, true
}

func pathCrossesSymlink(workDir string, relative string) bool {
	current := filepath.Clean(workDir)
	for _, part := range strings.Split(filepath.Clean(relative), string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return true
		}
	}
	return false
}

func executableRegularFileMode(workDir string, relative string) (string, bool) {
	info, err := os.Lstat(filepath.Join(workDir, relative))
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return "", false
	}
	return fmt.Sprintf("%#o", info.Mode().Perm()), true
}

func pathTrackedInIndex(ctx context.Context, workDir string, relative string) bool {
	tracked, answered := indexTracksExactPath(ctx, workDir, relative)
	return answered && tracked
}

func pathAbsentFromWorktreeAndIndex(ctx context.Context, workDir string, relative string) bool {
	_, err := os.Lstat(filepath.Join(workDir, relative))
	if err == nil {
		return false
	}
	if !errors.Is(err, os.ErrNotExist) {
		return false
	}
	tracked, answered := indexTracksExactPath(ctx, workDir, relative)
	// A failed query leaves absence unproven, so the commit boundary remains
	// responsible for the path.
	return answered && !tracked
}

func indexTracksExactPath(ctx context.Context, workDir string, relative string) (tracked bool, answered bool) {
	result, err := runGitCommand(ctx, workDir, "ls-files", "-z", "--", relative)
	if err != nil {
		return false, false
	}
	want := filepath.ToSlash(filepath.Clean(relative))
	for _, path := range strings.Split(result.Stdout, "\x00") {
		if path == want {
			return true, true
		}
	}
	return false, true
}

func (engine *Engine) publishDroppedStagePath(ctx context.Context, runID string, ordinal int, taskID string, artifactLabel string, drop DroppedStagePath) error {
	payload := map[string]any{
		"decision": "dropped",
		"path":     drop.Path,
		"reason":   drop.Reason,
	}
	summary := ""
	if drop.Reason == projectConfigOutsideAuthorizationReason || drop.Reason == projectConfigNonTaskCommitExclusionReason {
		fmt.Fprintf(engine.deps.Progress, "roundfix: Project Config %s omitted from the commit: %s\n", drop.Path, drop.Reason)
		summary = fmt.Sprintf("Project Config %s omitted from the commit: %s.", drop.Path, drop.Reason)
	} else if drop.Reason == executableStagePathReason {
		payload["mode"] = drop.Mode
		suffix := ""
		if taskID != "" {
			suffix = " unless the Spec's _authorization.md lists the path under executables"
		}
		fmt.Fprintf(engine.deps.Progress, "roundfix: refused executable file %s (mode %s); build artifacts and deliberately executable repository files are not valid Work Item output%s\n", drop.Path, drop.Mode, suffix)
		summary = fmt.Sprintf("Executable file %s refused with mode %s; build artifacts and deliberately executable repository files are not valid Work Item output%s.", drop.Path, drop.Mode, suffix)
	} else if drop.Reason == absentStagePathReason {
		fmt.Fprintf(engine.deps.Progress, "roundfix: path %s is absent from the worktree and index; omitted from the commit\n", drop.Path)
		summary = fmt.Sprintf("Path %s omitted from the commit: %s.", drop.Path, drop.Reason)
	} else {
		fmt.Fprintf(engine.deps.Progress, "roundfix: %s %s kept outside the repository; omitted from the commit\n", artifactLabel, drop.Path)
		summary = fmt.Sprintf("%s %s kept outside the repository: %s.", artifactLabel, drop.Path, drop.Reason)
	}
	if taskID != "" {
		payload["task"] = taskID
		if err := engine.publishTaskEvent(ctx, runID, ordinal, taskID, runevent.KindDaemonCommit, summary, payload); err != nil {
			return fmt.Errorf("publish dropped artifact event for run %q Task %s: %w", runID, taskID, err)
		}
		return nil
	}
	if err := engine.publishDaemonEvent(ctx, runID, ordinal, runevent.KindDaemonCommit, summary, payload); err != nil {
		return fmt.Errorf("publish dropped artifact event for run %q: %w", runID, err)
	}
	return nil
}

func taskPromptPath(plan TaskPlan, taskPath string) string {
	if relative, err := filepath.Rel(plan.WorkDir, taskPath); err == nil && pathStaysInside(relative) {
		return relative
	}
	return taskPath
}

func artifactCommitPath(plan TaskPlan, artifactPath string) string {
	if relative, err := filepath.Rel(plan.WorkDir, artifactPath); err == nil && pathStaysInside(relative) {
		return relative
	}
	return artifactPath
}

func pathStaysInside(relative string) bool {
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}

// TaskCommitMessage derives the Task commit message from the task
// frontmatter (ADR 0013): `<type>: <task title>` with the title's first
// rune lowercased, where docs, test, and chore pass through and every
// other type maps to feat, plus the
// Roundfix-Spec and Roundfix-Task trailers separated from the subject by a
// blank line per git trailer convention.
func TaskCommitMessage(slug string, task spec.Task) string {
	return fmt.Sprintf("%s: %s\n\nRoundfix-Spec: %s\nRoundfix-Task: %s", taskCommitType(task.Type), lowerFirstRune(task.Title), slug, task.ID)
}

func taskCommitType(taskType spec.TaskType) string {
	switch taskType {
	case spec.TaskTypeDocs, spec.TaskTypeTest, spec.TaskTypeChore:
		return string(taskType)
	default:
		return "feat"
	}
}

func lowerFirstRune(value string) string {
	first, size := utf8.DecodeRuneInString(value)
	if first == utf8.RuneError && size == 0 {
		return value
	}
	lowered := unicode.ToLower(first)
	if lowered == first {
		return value
	}
	return string(lowered) + value[size:]
}

const qaRepositoryVerificationUnconfiguredPrompt = "Repository Verification: run it in this gate; no command is configured for the Daemon.\n"

type qaFileSnapshotter interface {
	snapshotFiles(context.Context, string) ([]string, error)
}

func (engine *Engine) snapshotQAPaths(ctx context.Context, workDir string) ([]string, error) {
	if snapshotter, ok := engine.deps.Worktree.(qaFileSnapshotter); ok {
		return snapshotter.snapshotFiles(ctx, workDir)
	}
	return engine.deps.Worktree.Snapshot(ctx, workDir)
}

func (engine *Engine) runQARepositoryVerification(ctx context.Context, plan TaskPlan, qaTask spec.Task, ordinal int, mechanicalResult *speccheck.MechanicalResult) (string, []string, error) {
	if mechanicalResult.Blocking {
		return "", nil, nil
	}
	command := strings.TrimSpace(plan.RepositoryVerification)
	if command == "" {
		return qaRepositoryVerificationUnconfiguredPrompt, nil, nil
	}
	if err := engine.deps.Runs.UpdateRunState(ctx, plan.RunID, store.StateVerifying); err != nil {
		return "", nil, fmt.Errorf("update run %q to state %q before QA Task %s repository Verification: %w", plan.RunID, store.StateVerifying, qaTask.ID, err)
	}
	request := verificationAttemptRequest{
		Step:                    fmt.Sprintf("QA Task %s repository Verification", qaTask.ID),
		RunID:                   plan.RunID,
		WorkDir:                 plan.WorkDir,
		ArtifactDir:             plan.ArtifactDir,
		BatchNumber:             ordinal,
		WorkItem:                qaTask.ID,
		Attempt:                 1,
		Mode:                    verificationShared,
		Capacity:                plan.VerificationConcurrency,
		TemporaryRetryAvailable: false,
		Commands:                []string{command},
		Publish: func(ctx context.Context, summary string, payload map[string]any) error {
			if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, qaTask.ID, runevent.KindDaemonVerification, summary, payload); err != nil {
				return fmt.Errorf("publish repository Verification event for run %q QA Task %s: %w", plan.RunID, qaTask.ID, err)
			}
			return nil
		},
	}
	verificationWindowBefore, err := engine.snapshotQAPaths(ctx, plan.WorkDir)
	if err != nil {
		return "", nil, err
	}
	outcome, verificationErr := engine.runTaskVerificationRequest(ctx, plan, qaTask, request)
	verificationWindowAfter, snapshotErr := engine.snapshotQAPaths(ctx, plan.WorkDir)
	if verificationErr != nil {
		return "", nil, verificationErr
	}
	if snapshotErr != nil {
		return "", nil, snapshotErr
	}
	verificationWindowPaths := diffSnapshots(verificationWindowBefore, verificationWindowAfter)
	if outcome.CommandFailure != nil {
		status := strings.TrimPrefix(verificationExitStatus(outcome.CommandFailure), "exit status ")
		mechanicalResult.PreconditionRefusal = spec.PreconditionRefusal{
			CheckName: command,
			Reason: fmt.Sprintf(
				"exited %s; diagnostics: %s",
				status,
				qaRepositoryVerificationDiagnostics(outcome.CommandFailure.OutputPath),
			),
		}
		mechanicalResult.PreconditionRefused = true
		mechanicalResult.Blocking = true
		return "", verificationWindowPaths, nil
	}
	if outcome.UnknownCause != nil {
		cause := "cause unavailable"
		if outcome.UnknownCause.Err != nil {
			if observed := terminalReasonLine(outcome.UnknownCause.Err.Error()); observed != "" {
				cause = observed
			}
		}
		mechanicalResult.PreconditionRefusal = spec.PreconditionRefusal{
			CheckName: command,
			Reason: fmt.Sprintf(
				"outcome unobserved: %s; diagnostics: %s",
				cause,
				qaRepositoryVerificationRetainedDiagnostics(outcome.UnknownCause.DiagnosticPath),
			),
		}
		mechanicalResult.PreconditionRefused = true
		mechanicalResult.Blocking = true
		return "", verificationWindowPaths, nil
	}
	return fmt.Sprintf(
		"Repository Verification: already run by the Daemon outside the Agent sandbox.\n"+
			"- command: %s\n"+
			"- verdict: pass (exit 0)\n"+
			"- diagnostics: removed on success\n"+
			"Record this as the static gate result. Do not run the repository Verification again.\n",
		command,
	), verificationWindowPaths, nil
}

func qaRepositoryVerificationDiagnostics(path string) string {
	if path = strings.TrimSpace(path); path != "" {
		return path
	}
	return "not retained"
}

func qaRepositoryVerificationRetainedDiagnostics(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "not retained"
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "not retained"
	}
	return path
}

// runQAGate runs the qa-gate step as the Run's last Batch: before-snapshot,
// mechanical stage and report materialization, conditional Agent audit,
// verdict settlement from the newest QA Report frontmatter, daemon.qa Run
// Events, and the QA Report commit. A blocking mechanical result withholds the
// Agent; a non-blocking result seeds the report that Agent completes. The qa
// Task settles from the verdict before the report commit, so its task file
// rides with the report. The returned error is reserved for Stop Requests and
// infrastructure failures.
func (engine *Engine) runQAGate(ctx context.Context, plan TaskPlan, qaTask spec.Task, ordinal int) (verdict string, reportPath string, accepted bool, err error) {
	if err := ctx.Err(); err != nil {
		if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
			return "", "", false, fmt.Errorf("publish stop event for run %q before the QA step: %w", plan.RunID, errors.Join(err, publishErr))
		}
		return "", "", false, fmt.Errorf("stop run %q before the QA step: %w", plan.RunID, err)
	}
	// The before-snapshot keeps everything already dirty out of the QA
	// Report commit: only the QA step's own report and evidence ride in it.
	before, err := engine.snapshotQAPaths(ctx, plan.WorkDir)
	if err != nil {
		return "", "", false, err
	}
	prior, imported, err := engine.importPriorQAPass(ctx, plan, ordinal)
	if err != nil {
		return "", "", false, err
	}
	promptContext, err := engine.buildQAPromptContext(ctx, plan, qaTask, prior)
	if err != nil {
		return "", "", false, fmt.Errorf("build QA prompt context for run %q: %w", plan.RunID, err)
	}
	mechanicalRequest, err := engine.qaMechanicalRequest(ctx, plan, qaTask, promptContext.PreviousReportPath)
	if err != nil {
		return "", "", false, fmt.Errorf("build mechanical-stage request for run %q: %w", plan.RunID, err)
	}
	mechanicalStarted := time.Now()
	mechanicalResult, err := engine.deps.MechanicalStage.Run(ctx, mechanicalRequest)
	rerunRows := 0
	for _, disposition := range mechanicalResult.Dispositions {
		if !disposition.Carried {
			rerunRows++
		}
	}
	if err != nil {
		payload := map[string]any{
			"phase":        "mechanical",
			"carried_rows": len(mechanicalResult.Carried),
			"rerun_rows":   rerunRows,
			"outcome":      "error",
			"duration_ms":  time.Since(mechanicalStarted).Milliseconds(),
			"error":        terminalReasonLine(err.Error()),
		}
		if publishErr := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
			fmt.Sprintf("QA mechanical stage errored for Spec %s.", plan.Spec.Slug), payload,
		); publishErr != nil {
			return "", "", false, fmt.Errorf("run QA mechanical stage for run %q: %w", plan.RunID, errors.Join(err, publishErr))
		}
		return "", "", false, fmt.Errorf("run QA mechanical stage for run %q: %w", plan.RunID, err)
	}
	if imported && strings.TrimSpace(plan.FormatCommand) != "" {
		if err := engine.formatQADirectory(ctx, plan, ordinal, "imported", prior.Files, ""); err != nil {
			return "", "", false, err
		}
	}
	repositoryVerificationPrompt, verificationWindowPaths, verificationErr := engine.runQARepositoryVerification(ctx, plan, qaTask, ordinal, &mechanicalResult)
	if verificationErr != nil {
		if isStop(ctx, verificationErr) && ctx.Err() != nil {
			if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
				return "", "", false, fmt.Errorf("publish stop event for run %q during QA repository Verification: %w", plan.RunID, errors.Join(verificationErr, publishErr))
			}
		}
		return "", "", false, fmt.Errorf("run repository Verification for run %q QA Task %s: %w", plan.RunID, qaTask.ID, verificationErr)
	}
	reportPath, err = engine.writeMechanicalQAReport(ctx, plan, mechanicalResult)
	if err != nil {
		return "", "", false, fmt.Errorf("materialize QA mechanical result for run %q: %w", plan.RunID, err)
	}
	seededReportPath := reportPath
	if !filepath.IsAbs(seededReportPath) {
		seededReportPath = filepath.Join(plan.WorkDir, seededReportPath)
	}
	seededReport, err := spec.ReadQAReportFile(seededReportPath)
	if err != nil {
		return "", "", false, fmt.Errorf("read seeded QA Report for run %q: %w", plan.RunID, err)
	}
	auditorEvidence, err := engine.resolveQAAuditorEvidence(ctx, plan)
	if err != nil {
		return "", "", false, fmt.Errorf("resolve auditor evidence for run %q: %w", plan.RunID, err)
	}
	auditedHead, err := qaAuditedHead(ctx, plan.WorkDir)
	if err != nil {
		return "", "", false, fmt.Errorf("resolve audited head for run %q: %w", plan.RunID, err)
	}
	evidenceDir := filepath.ToSlash(filepath.Join(filepath.Dir(reportPath), "evidence", strings.TrimSuffix(filepath.Base(reportPath), ".md")))
	if err := engine.publishAuditorStalenessWarning(ctx, plan, ordinal, reportPath, auditorEvidence); err != nil {
		return "", "", false, fmt.Errorf("publish auditor staleness warning for run %q: %w", plan.RunID, err)
	}
	mechanicalSummary := fmt.Sprintf("QA mechanical stage seeded %s for Spec %s.", reportPath, plan.Spec.Slug)
	if mechanicalResult.Blocking {
		mechanicalSummary = fmt.Sprintf("QA mechanical stage blocked Spec %s with %d finding(s).", plan.Spec.Slug, len(mechanicalResult.Findings))
	}
	if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA, mechanicalSummary,
		map[string]any{
			"phase":        "mechanical",
			"outcome":      "materialized",
			"blocking":     mechanicalResult.Blocking,
			"findings":     len(mechanicalResult.Findings),
			"blocked_rows": len(mechanicalResult.Blocked),
			"carried_rows": len(mechanicalResult.Carried),
			"rerun_rows":   rerunRows,
			"skips":        len(mechanicalResult.Skips),
			"duration_ms":  time.Since(mechanicalStarted).Milliseconds(),
			"report":       reportPath,
		},
	); err != nil {
		return "", "", false, fmt.Errorf("publish QA mechanical event for run %q: %w", plan.RunID, err)
	}
	fmt.Fprintln(engine.deps.Progress, mechanicalSummary)
	if err := engine.stopTaskCycleIfRequested(ctx, plan, ordinal); err != nil {
		return "", "", false, fmt.Errorf("stop run %q after the QA mechanical stage: %w", plan.RunID, err)
	}

	if !mechanicalResult.Blocking {
		if err := engine.deps.Runs.UpdateRunState(ctx, plan.RunID, store.StateResolvingWithAgent); err != nil {
			return "", "", false, fmt.Errorf("update run %q to state %q before the QA step: %w", plan.RunID, store.StateResolvingWithAgent, err)
		}
		// The Run Worktree checkout, its Run Branch, and the Spec's target
		// branch ride along as facts: the gate reasons about the user's branch,
		// which this checkout structurally cannot name on its own.
		pullRequest, pullRequestResolved := engine.resolveQAPullRequest(ctx, plan.WorkDir, plan.TargetBranch)
		prompt, promptErr := agent.BuildQAPrompt(agent.QAPromptRequest{
			SpecSlug:           plan.Spec.Slug,
			SpecDir:            plan.Spec.Dir,
			PRDPath:            filepath.Join(plan.Spec.Dir, "_prd.md"),
			Context:            promptContext.Bundle,
			PreviousReportPath: promptContext.PreviousReportPath,
			PreviousReportHead: promptContext.PreviousReportHead,
			RunBranch:          plan.RunWorktree.Branch,
			TargetBranch:       plan.TargetBranch,
			UserCheckout:       plan.RunWorktree.UserRoot,

			PullRequest:         pullRequest,
			PullRequestResolved: pullRequestResolved,
		})
		if promptErr != nil {
			return "", "", false, fmt.Errorf("build QA prompt for run %q: %w", plan.RunID, promptErr)
		}
		prompt += fmt.Sprintf("\nSeeded QA Report: %s\nComplete this report in place, preserving its materialized mechanical rows and skips; do not create another QA Report.\n", reportPath)
		prompt += fmt.Sprintf("Run Worktree: %s\nAudited head: %s\nEvidence directory: %s/\nBuild and run every executable a row exercises inside this Run Worktree, list their paths in user_flow_executables, write this pass's evidence under the evidence directory, and never copy, replay or cite evidence or an executable an earlier Run left.\n", plan.WorkDir, auditedHead, evidenceDir)
		prompt += "Add each row of the matrix to the seeded Results table directly below its last row, with no blank line before it and the same three columns, #, Status and Provenance; a row after a blank line is outside the table, and the report is refused naming that line.\n"
		if auditorEvidence.SelfAudit {
			prompt += "Self-audit: build roundfix from this Run Worktree with make build, run every public-CLI row with ./bin/roundfix and never a roundfix found on PATH, and record its --version line as user_flow_binary.\n"
		}
		prompt += "\n" + repositoryVerificationPrompt
		logPath := agentLogPath(plan.AgentLogs, plan.ArtifactDir, plan.RunID, ordinal)
		fmt.Fprintf(engine.deps.Progress, "QA step (Batch %03d) for Spec %s\n", ordinal, plan.Spec.Slug)
		if logPath != "" {
			fmt.Fprintf(engine.deps.Progress, "Agent log: %s\n", logPath)
		}
		owner, ownerErr := engine.qaAgentSessionOwner(plan, ordinal)
		if ownerErr != nil {
			return "", "", false, ownerErr
		}
		if owner != nil {
			owner.reportPath = reportPath
			if !filepath.IsAbs(owner.reportPath) {
				owner.reportPath = filepath.Join(plan.WorkDir, reportPath)
			}
			owner.reportPending = func() bool {
				report, readErr := spec.ReadQAReportFile(owner.reportPath)
				return readErr == nil && report.Verdict == spec.VerdictPending
			}
		}
		defer func() {
			if closeErr := owner.Close(context.WithoutCancel(ctx)); closeErr != nil && err == nil {
				err = fmt.Errorf("close Agent Session for run %q QA step: %w", plan.RunID, closeErr)
			}
		}()
		agentCtx, cancelAgent := context.WithCancel(ctx)
		turn, runErr := engine.runAgentSession(agentCtx, owner, agent.ExecuteRequest{
			Runtime:     plan.Runtime,
			Session:     plan.Session,
			RunID:       plan.RunID,
			Batch:       rounds.Batch{Number: ordinal},
			LogPath:     logPath,
			ArtifactDir: plan.ArtifactDir,
			Prompt:      prompt,
			GitRoot:     plan.WorkDir,
		})
		cancelAgent()
		if runErr != nil {
			var lost *lostRolloutExhaustedError
			var provider *providerSystemErrorExhaustedError
			if errors.As(runErr, &lost) || errors.As(runErr, &provider) {
				if settleErr := engine.settleTask(ctx, plan, qaTask, ordinal, spec.StatusFailed, agentFailureReason(runErr, "")); settleErr != nil {
					return "", "", false, settleErr
				}
				return spec.VerdictPending, reportPath, false, nil
			}
			return "", "", false, fmt.Errorf("run Agent for run %q QA step: %w", plan.RunID, runErr)
		}
		if plan.runBudget.expiredAt(engine.deps.Now()) {
			return "", "", false, fmt.Errorf("stop run %q after the QA step Agent: %w", plan.RunID, context.DeadlineExceeded)
		}
		if err := ctx.Err(); err != nil {
			if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
				return "", "", false, fmt.Errorf("publish stop event for run %q after the QA step Agent: %w", plan.RunID, errors.Join(err, publishErr))
			}
			return "", "", false, fmt.Errorf("stop run %q after the QA step Agent: %w", plan.RunID, err)
		}
		if len(turn.BackgroundTasks) > 0 {
			report, readErr := spec.ReadQAReportFile(seededReportPath)
			if readErr == nil && report.Verdict == spec.VerdictPending {
				names := make([]string, len(turn.BackgroundTasks))
				for index, task := range turn.BackgroundTasks {
					names[index] = fmt.Sprintf("%s (%s: %s)", task.ID, task.Tool, task.Description)
				}
				reason := "unfinished turn: the QA turn ended with its report pending after starting background task " + strings.Join(names, "; ")
				if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, qaTask.ID, runevent.KindDaemonTask, reason,
					map[string]any{"phase": "turn_unfinished", "scope_kind": "qa", "scope_id": qaTask.ID, "background_tasks": turn.BackgroundTasks},
				); err != nil {
					return "", "", false, err
				}
				if err := engine.settleTask(ctx, plan, qaTask, ordinal, spec.StatusFailed, reason); err != nil {
					return "", "", false, err
				}
				return spec.VerdictPending, reportPath, false, nil
			}
		}
		newestReport, links, linkErr := unresolvedQAEvidenceLinks(ctx, plan.Spec.Dir)
		if linkErr != nil {
			return "", "", false, linkErr
		}
		borrowedReport, borrowed, borrowedErr := borrowedQAEvidence(ctx, plan, prior, auditedHead)
		if borrowedErr != nil {
			return "", "", false, borrowedErr
		}
		var repairPrompt string
		if len(links) > 0 {
			message := fmt.Sprintf("QA evidence links unresolved: %d; returning the QA turn once.", len(links))
			if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
				message, qaEvidenceLinksPayload("repair", links)); err != nil {
				return "", "", false, err
			}
			fmt.Fprintln(engine.deps.Progress, message)
			repairPrompt = qaEvidenceLinkRepairPrompt(newestReport, links)
		}
		if len(borrowed) > 0 {
			message := fmt.Sprintf("QA evidence does not belong to this Run: %d item(s); returning the QA turn once.", len(borrowed))
			if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
				message, qaBorrowedEvidencePayload("repair", borrowed)); err != nil {
				return "", "", false, err
			}
			fmt.Fprintln(engine.deps.Progress, message)
			repairPrompt += qaBorrowedEvidenceRepairPrompt(borrowedReport, plan.WorkDir, auditedHead, evidenceDir, borrowed)
		}
		resultsReport, resultsErr := spec.NewestQAReport(plan.Spec.Dir)
		if resultsErr != nil && !errors.Is(resultsErr, spec.ErrNoQAReport) {
			return "", "", false, fmt.Errorf("find QA Report for Results table check: %w", resultsErr)
		}
		if resultsErr == nil {
			report, readErr := spec.ReadQAReportFile(resultsReport)
			var pathErr *os.PathError
			if errors.As(readErr, &pathErr) {
				return "", "", false, fmt.Errorf("read QA Report for Results table check: %w", readErr)
			}
			// Parse diagnostics keep their existing unreadable-verdict settlement.
			if readErr == nil && report.ResultsBreak != nil {
				brk := *report.ResultsBreak
				message := fmt.Sprintf("QA Report Results row outside the Results table at line %d; returning the QA turn once.", brk.Line)
				if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
					message, map[string]any{"phase": "results_table", "outcome": "repair", "report": resultsReport, "line": brk.Line}); err != nil {
					return "", "", false, err
				}
				fmt.Fprintln(engine.deps.Progress, message)
				repairPrompt += qaResultsRepairPrompt(resultsReport, brk)
			}
		}
		if repairPrompt != "" {
			agentCtx, cancelAgent := context.WithCancel(ctx)
			turn, runErr := engine.runAgentSession(agentCtx, owner, agent.ExecuteRequest{
				UsageStage:  "repair",
				Runtime:     plan.Runtime,
				Session:     plan.Session,
				RunID:       plan.RunID,
				Batch:       rounds.Batch{Number: ordinal},
				LogPath:     logPath,
				ArtifactDir: plan.ArtifactDir,
				Prompt:      repairPrompt,
				GitRoot:     plan.WorkDir,
			})
			cancelAgent()
			if runErr != nil {
				var lost *lostRolloutExhaustedError
				var provider *providerSystemErrorExhaustedError
				if errors.As(runErr, &lost) || errors.As(runErr, &provider) {
					if settleErr := engine.settleTask(ctx, plan, qaTask, ordinal, spec.StatusFailed, agentFailureReason(runErr, "")); settleErr != nil {
						return "", "", false, settleErr
					}
					return spec.VerdictPending, reportPath, false, nil
				}
				return "", "", false, fmt.Errorf("run Agent for run %q QA step: %w", plan.RunID, runErr)
			}
			if plan.runBudget.expiredAt(engine.deps.Now()) {
				return "", "", false, fmt.Errorf("stop run %q after the QA step Agent: %w", plan.RunID, context.DeadlineExceeded)
			}
			if err := ctx.Err(); err != nil {
				if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
					return "", "", false, fmt.Errorf("publish stop event for run %q after the QA step Agent: %w", plan.RunID, errors.Join(err, publishErr))
				}
				return "", "", false, fmt.Errorf("stop run %q after the QA step Agent: %w", plan.RunID, err)
			}
			if len(turn.BackgroundTasks) > 0 {
				report, readErr := spec.ReadQAReportFile(seededReportPath)
				if readErr == nil && report.Verdict == spec.VerdictPending {
					names := make([]string, len(turn.BackgroundTasks))
					for index, task := range turn.BackgroundTasks {
						names[index] = fmt.Sprintf("%s (%s: %s)", task.ID, task.Tool, task.Description)
					}
					reason := "unfinished turn: the QA turn ended with its report pending after starting background task " + strings.Join(names, "; ")
					if err := engine.publishTaskEvent(ctx, plan.RunID, ordinal, qaTask.ID, runevent.KindDaemonTask, reason,
						map[string]any{"phase": "turn_unfinished", "scope_kind": "qa", "scope_id": qaTask.ID, "background_tasks": turn.BackgroundTasks},
					); err != nil {
						return "", "", false, err
					}
					if err := engine.settleTask(ctx, plan, qaTask, ordinal, spec.StatusFailed, reason); err != nil {
						return "", "", false, err
					}
					return spec.VerdictPending, reportPath, false, nil
				}
			}
		}
	}
	var eligibilityErr error
	verdict, reportPath, accepted, eligibilityErr = engine.settleQAVerdict(
		plan,
		seededReport.AuditingBinary,
		seededReport.AuditorStaleness,
		auditorEvidence,
		auditedHead,
	)
	if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
		fmt.Sprintf("QA verdict %s for Spec %s.", verdict, plan.Spec.Slug),
		map[string]any{"phase": "verdict", "verdict": verdict, "report": reportPath},
	); err != nil {
		return "", "", false, fmt.Errorf("publish QA event for run %q: %w", plan.RunID, err)
	}
	fmt.Fprintf(engine.deps.Progress, "QA verdict: %s\n", verdict)
	qaStatus := spec.StatusFailed
	qaReason := fmt.Sprintf("QA verdict %s", verdict)
	if accepted {
		qaStatus = spec.StatusCompleted
		qaReason = ""
	} else if eligibilityErr != nil && verdict == qaVerdictUnreadable {
		qaReason = fmt.Sprintf("QA verdict unreadable: %v", eligibilityErr)
	} else if eligibilityErr != nil && (verdict == spec.VerdictPass || verdict == spec.VerdictPartial) {
		qaReason = fmt.Sprintf("QA verdict %s not accepted: %v", verdict, eligibilityErr)
	}
	if err := engine.recordQAEvidenceSnapshots(ctx, plan, ordinal, reportPath, auditedHead); err != nil {
		return "", "", false, err
	}
	prepared, err := engine.prepareQAReportCommit(ctx, plan, before, verificationWindowPaths, reportPath, qaTask, prior.Files...)
	if err != nil {
		return "", "", false, err
	}
	// The first scan keeps a secret away from the formatter and its diagnostics;
	// the second reads the formatted bytes the commit stages.
	matches, err := scanQAReportPaths(ctx, plan.WorkDir, prepared.paths)
	if err != nil {
		return "", "", false, err
	}
	if len(matches) == 0 && len(prepared.paths) > 0 {
		if err := engine.formatQADirectory(ctx, plan, ordinal, "commit", prepared.paths, verdict); err != nil {
			return "", "", false, err
		}
		prepared.formatted = true
		if matches, err = scanQAReportPaths(ctx, plan.WorkDir, prepared.paths); err != nil {
			return "", "", false, err
		}
	}
	var binaryPaths []string
	if len(matches) == 0 {
		binaryPaths, err = nonImageQAReportEvidence(ctx, plan.WorkDir, reportPath, prepared.paths)
		if err != nil {
			return "", "", false, err
		}
		if len(binaryPaths) > 0 {
			qaStatus, accepted = spec.StatusFailed, false
			qaReason = "QA evidence carries a non-image binary: " + strings.Join(binaryPaths, "; ")
		}
	}
	if len(matches) > 0 {
		qaStatus, accepted = spec.StatusFailed, false
		details := make([]string, len(matches))
		for index, match := range matches {
			details[index] = match.String()
		}
		qaReason = "QA evidence carries a secret: " + strings.Join(details, "; ")
	}
	var unresolvedLinks []spec.UnresolvedEvidenceLink
	if len(matches) == 0 && len(binaryPaths) == 0 {
		_, unresolvedLinks, err = unresolvedQAEvidenceLinks(ctx, plan.Spec.Dir)
		if err != nil {
			return "", "", false, err
		}
		if len(unresolvedLinks) > 0 {
			qaStatus, accepted = spec.StatusFailed, false
			qaReason = spec.EvidenceLinksError{Links: unresolvedLinks}.Error()
		}
	}
	var borrowed []spec.BorrowedEvidence
	if len(matches) == 0 && len(binaryPaths) == 0 && len(unresolvedLinks) == 0 {
		_, borrowed, err = borrowedQAEvidence(ctx, plan, prior, auditedHead)
		if err != nil {
			return "", "", false, err
		}
		if len(borrowed) > 0 {
			qaStatus, accepted = spec.StatusFailed, false
			qaReason = spec.BorrowedEvidenceError{Evidence: borrowed}.Error()
		}
	}

	if err := engine.settleTask(ctx, plan, qaTask, ordinal, qaStatus, qaReason); err != nil {
		return "", "", false, err
	}
	plan.runBudget.renew(engine.deps.Now(), qaTask.ID)
	if len(matches) > 0 {
		locations := make([]map[string]any, len(matches))
		for index, match := range matches {
			locations[index] = map[string]any{"path": match.Path, "line": match.Line, "kind": match.Kind}
		}
		message := fmt.Sprintf("QA Report refused: %d Secret Match(es)", len(matches))
		if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
			message, map[string]any{"phase": "secret_scan", "matches": locations}); err != nil {
			return "", "", false, err
		}
		fmt.Fprintln(engine.deps.Progress, message)
		return verdict, reportPath, false, nil
	}
	if len(binaryPaths) > 0 {
		message := fmt.Sprintf("QA Report refused: %d non-image binary file(s)", len(binaryPaths))
		if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
			message, map[string]any{"phase": "evidence_binary", "paths": binaryPaths}); err != nil {
			return "", "", false, err
		}
		fmt.Fprintln(engine.deps.Progress, message)
		return verdict, reportPath, false, nil
	}
	if len(unresolvedLinks) > 0 {
		message := fmt.Sprintf("QA Report refused: %d unresolved evidence link(s)", len(unresolvedLinks))
		if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
			message, qaEvidenceLinksPayload("refused", unresolvedLinks)); err != nil {
			return "", "", false, err
		}
		fmt.Fprintln(engine.deps.Progress, message)
		return verdict, reportPath, false, nil
	}

	if len(borrowed) > 0 {
		message := fmt.Sprintf("QA Report refused: %d borrowed evidence item(s)", len(borrowed))
		if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
			message, qaBorrowedEvidencePayload("refused", borrowed)); err != nil {
			return "", "", false, err
		}
		fmt.Fprintln(engine.deps.Progress, message)
		return verdict, reportPath, false, nil
	}

	if err := engine.commitPreparedQAReport(ctx, plan, ordinal, verdict, reportPath, qaTask, prepared); err != nil {
		return "", "", false, err
	}
	return verdict, reportPath, accepted, nil
}

func borrowedQAEvidence(ctx context.Context, plan TaskPlan, prior priorQAPass, auditedHead string) (string, []spec.BorrowedEvidence, error) {
	reportPath, err := spec.NewestQAReport(plan.Spec.Dir)
	if errors.Is(err, spec.ErrNoQAReport) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, fmt.Errorf("find QA Report for evidence binding check: %w", err)
	}
	report, err := spec.ReadQAReportFile(reportPath)
	if err != nil {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			return "", nil, fmt.Errorf("read QA Report for evidence binding check: %w", err)
		}
		// An invalid report already settles unreadable with its parse diagnostic;
		// evidence binding must not turn that refusal into an infrastructure error.
		return reportPath, nil, nil
	}
	if report.ResultsBreak != nil {
		// Eligibility owns the table refusal; evidence binding cannot read its rows.
		return reportPath, nil, nil
	}
	options := spec.BorrowedEvidenceOptions{
		RunBranchPrefix: store.RunBranchPrefix,
		RunBranch:       plan.RunWorktree.Branch,
		AuditedHead:     auditedHead,
		ImportCommit:    prior.Commit,
		ImportedPaths:   prior.Files,
	}
	evidence, err := spec.FindBorrowedEvidence(ctx, reportPath, options)
	if err != nil {
		return "", nil, fmt.Errorf("check QA Report evidence binding: %w", err)
	}
	return reportPath, evidence, nil
}

func qaResultsRepairPrompt(reportPath string, brk spec.QAResultsBreak) string {
	return fmt.Sprintf("QA Report Results rows lie outside the Results table.\nReport: %s\n%s; %s.\nKeep every row in the seeded Results table, directly below its last row, with no blank line before it and the same three columns; never change a verdict or a row status.\n", reportPath, brk.Detail(), brk.Repair())
}

func qaBorrowedEvidenceRepairPrompt(reportPath, workDir, auditedHead, evidenceDir string, evidence []spec.BorrowedEvidence) string {
	var prompt strings.Builder
	fmt.Fprintf(&prompt, "QA evidence does not belong to this Run.\nReport: %s\nRun Worktree: %s\nAudited head: %s\nEvidence directory: %s/\n", reportPath, workDir, auditedHead, evidenceDir)
	for _, item := range evidence {
		fmt.Fprintf(&prompt, "- %s (line %d, %s)\n", item.Subject, item.Line, item.Reason)
	}
	prompt.WriteString("Run each affected row again at the audited head with executables built in this Run Worktree, write its evidence under the evidence directory, update its links and user_flow_executables, and never copy, replay or cite evidence an earlier Run left; never change a verdict or a row the new evidence does not support.\n")
	return prompt.String()
}

func qaBorrowedEvidencePayload(outcome string, evidence []spec.BorrowedEvidence) map[string]any {
	items := make([]map[string]any, len(evidence))
	for index, item := range evidence {
		items[index] = map[string]any{"subject": item.Subject, "line": item.Line, "reason": item.Reason}
	}
	return map[string]any{"phase": "evidence_binding", "outcome": outcome, "items": items}
}

// A missing report keeps the existing missing-verdict settlement. Other read
// and Git errors halt the Run rather than becoming an evidence refusal.
func unresolvedQAEvidenceLinks(ctx context.Context, specDir string) (string, []spec.UnresolvedEvidenceLink, error) {
	reportPath, err := spec.NewestQAReport(specDir)
	if errors.Is(err, spec.ErrNoQAReport) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, fmt.Errorf("find QA Report for evidence link check: %w", err)
	}
	links, err := spec.UnresolvedEvidenceLinks(ctx, reportPath)
	if err != nil {
		return "", nil, fmt.Errorf("check QA Report evidence links: %w", err)
	}
	return reportPath, links, nil
}

func qaEvidenceLinkRepairPrompt(reportPath string, links []spec.UnresolvedEvidenceLink) string {
	var prompt strings.Builder
	fmt.Fprintf(&prompt, "QA evidence links do not resolve in the committed tree.\nReport: %s\n", reportPath)
	for _, link := range links {
		fmt.Fprintf(&prompt, "- %s (line %d, %s)\n", link.Destination, link.Line, link.Reason)
	}
	prompt.WriteString("Save evidence under a name the repository does not ignore, such as a .txt extension, and update the link; restore a missing file or stop citing a file you did not keep; never change a verdict or a row to hide lost evidence.\n")
	return prompt.String()
}

func qaEvidenceLinksPayload(outcome string, links []spec.UnresolvedEvidenceLink) map[string]any {
	locations := make([]map[string]any, len(links))
	for index, link := range links {
		locations[index] = map[string]any{"link": link.Destination, "line": link.Line, "reason": link.Reason}
	}
	return map[string]any{"phase": "evidence_links", "outcome": outcome, "links": locations}
}

// scanQAReportPaths skips tracked deletions, which have no content to stage.
// Any other read failure refuses settlement and commit as infrastructure failure.
func scanQAReportPaths(ctx context.Context, workDir string, paths []string) ([]secretscan.Match, error) {
	var matches []secretscan.Match
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("scan QA Report paths: %w", err)
		}
		content, err := os.ReadFile(filepath.Join(workDir, path))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("scan QA Report path %q: %w", path, err)
		}
		matches = append(matches, secretscan.ScanContent(path, content)...)
	}
	return matches, nil
}

// nonImageQAReportEvidence reads only existing, prepared evidence paths.
// A read failure is infrastructure failure; diagnostics carry paths, never content.
func nonImageQAReportEvidence(ctx context.Context, workDir, reportPath string, paths []string) ([]string, error) {
	evidenceRoot := filepath.ToSlash(filepath.Join(filepath.Dir(reportPath), "evidence")) + "/"
	var binaryPaths []string
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("inspect QA evidence: %w", err)
		}
		if !strings.HasPrefix(filepath.ToSlash(path), evidenceRoot) {
			continue
		}
		file, err := os.Open(filepath.Join(workDir, path))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("open QA evidence path %q: %w", path, err)
		}
		probe, readErr := io.ReadAll(io.LimitReader(file, speccheck.EvidenceProbeBytes))
		closeErr := file.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return nil, fmt.Errorf("read QA evidence path %q: %w", path, err)
		}
		if !speccheck.ReadableEvidence(probe) {
			binaryPaths = append(binaryPaths, path)
		}
	}
	sort.Strings(binaryPaths)
	return binaryPaths, nil
}

func (engine *Engine) qaMechanicalRequest(ctx context.Context, plan TaskPlan, qaTask spec.Task, previousReportPath string) (speccheck.MechanicalRequest, error) {
	authorizationRequest, err := settlementMechanicalRequest(ctx, plan)
	if err != nil {
		return speccheck.MechanicalRequest{}, err
	}
	authorizationPath := authorizationRequest.AuthorizationPath
	authorizationReference := authorizationRequest.AuthorizationReference
	deliveryTargetRevision := authorizationRequest.DeliveryTargetRevision
	taskCommitsFromRunStart := authorizationRequest.TaskCommitsFromRunStart
	taskCommits, err := mechanicalTaskCommits(ctx, plan, deliveryTargetRevision, authorizationPath)
	if err != nil {
		return speccheck.MechanicalRequest{}, err
	}
	precondition, err := qaGatePrecondition(plan)
	if err != nil {
		return speccheck.MechanicalRequest{}, err
	}
	var assignedRepairs []speccheck.AssignedRepair
	if len(qaTask.AssignedRepairs) > 0 {
		assignedRepairs = make([]speccheck.AssignedRepair, len(qaTask.AssignedRepairs))
		for index, repair := range qaTask.AssignedRepairs {
			assignedRepairs[index] = speccheck.AssignedRepair{
				ID:     repair.ID,
				Path:   repair.Path,
				Before: repair.Before,
				After:  repair.After,
			}
		}
	}
	return speccheck.MechanicalRequest{
		RepoRoot:                plan.WorkDir,
		AuthorizationPath:       authorizationPath,
		AuthorizationReference:  authorizationReference,
		ConsumingSpec:           plan.Spec.Slug,
		DeliveryTargetRevision:  deliveryTargetRevision,
		TaskCommits:             taskCommits,
		TaskCommitsFromRunStart: taskCommitsFromRunStart,
		// Consequent-fix declarations are optional authored inputs. Until a
		// declaration exists, the detector records its presence-aware skip.
		ConsequentFixes: nil,
		ReportPath:      previousReportPath,
		TaskRepairPaths: append([]string(nil), qaTask.TaskRepairPaths...),
		AssignedRepairs: assignedRepairs,
		Precondition:    precondition,
	}, nil
}

// qaGatePrecondition runs the gate's own precondition — the Spec's strict Spec
// Consistency Check, named by speccheck.GatePreconditionCheck — and classifies
// it, so a contradiction the Spec still carries stops the gate here rather than
// after an Agent turn has been spent on it (ADR 0117). The classification is
// what keeps an undocumented term the Spec's own Vocabulary Contract selects a
// repair input the gate can act on instead of a refusal.
//
// A refusing precondition travels into the mechanical stage rather than
// short-circuiting it, because the stage owns deriving the refusal record the
// report is written from and every other detector still has an observation to
// contribute to that report.
func qaGatePrecondition(plan TaskPlan) (speccheck.GatePreconditionResult, error) {
	return specGatePrecondition(plan.SpecsRoot, plan.WorkDir, plan.Spec.Slug)
}

func specGatePrecondition(specsRoot, workDir, slug string) (speccheck.GatePreconditionResult, error) {
	checked, err := speccheck.Check(specsRoot, workDir, slug)
	if err != nil {
		return speccheck.GatePreconditionResult{}, fmt.Errorf("run %q for Spec %s: %w", speccheck.GatePreconditionCheck, slug, err)
	}
	speccheck.PromoteGaps(&checked)
	return speccheck.GatePrecondition(checked), nil
}

func mechanicalTaskCommits(ctx context.Context, plan TaskPlan, rangeStart, authorizationPath string) ([]speccheck.MechanicalTaskCommit, error) {
	if strings.TrimSpace(rangeStart) == "" || strings.TrimSpace(authorizationPath) == "" {
		return nil, nil
	}
	revisionRange := strings.TrimSpace(rangeStart) + "..HEAD"
	command := exec.CommandContext(ctx, "git", "-C", plan.WorkDir, "log", "--no-merges", "--reverse",
		"--format=%(trailers:key=Roundfix-Spec,valueonly,unfold)%x1f%(trailers:key=Roundfix-Task,valueonly,unfold)%x1f%H%x1e",
		revisionRange)
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("read Task commits for Spec %s: %w", plan.Spec.Slug, gitExecStderr(err))
	}
	tasks := make(map[string]spec.Task, len(plan.Tasks))
	for _, task := range plan.Tasks {
		if task.Type != spec.TaskTypeQA {
			tasks[task.ID] = task
		}
	}
	result := make([]speccheck.MechanicalTaskCommit, 0)
	for _, record := range bytes.Split(output, []byte{0x1e}) {
		parts := bytes.SplitN(bytes.TrimSpace(record), []byte{0x1f}, 3)
		if len(parts) != 3 {
			continue
		}
		specSlug := strings.TrimSpace(string(parts[0]))
		taskID := strings.TrimSpace(string(parts[1]))
		sha := strings.TrimSpace(string(parts[2]))
		if specSlug != plan.Spec.Slug {
			continue
		}
		task, known := tasks[taskID]
		if !known || sha == "" {
			continue
		}
		changed, err := mechanicalCommitPaths(ctx, plan.WorkDir, sha)
		if err != nil {
			return nil, err
		}
		intersectsGoverned := false
		for _, path := range changed {
			if speccheck.GovernedPath(path) {
				intersectsGoverned = true
				break
			}
		}
		if !intersectsGoverned {
			continue
		}
		result = append(result, speccheck.MechanicalTaskCommit{
			TaskID:   taskID,
			SHA:      sha,
			TaskFile: artifactCommitPath(plan, filepath.Join(plan.SpecsRoot, task.File)),
		})
	}
	return result, nil
}

// gitExecStderr surfaces the stderr bytes a failed git subprocess already
// captured, so operators see the cause instead of only "exit status N".
func gitExecStderr(err error) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && len(bytes.TrimSpace(exitErr.Stderr)) > 0 {
		return fmt.Errorf("%w (stderr: %s)", err, bytes.TrimSpace(exitErr.Stderr))
	}
	return err
}

func mechanicalCommitPaths(ctx context.Context, repoRoot, sha string) ([]string, error) {
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "diff-tree", "--no-commit-id", "--name-only", "-r", "--root", "-z", sha)
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("read changed paths for Task commit %s: %w", sha, gitExecStderr(err))
	}
	paths := make([]string, 0)
	for _, entry := range bytes.Split(output, []byte{0}) {
		if path := strings.TrimSpace(string(entry)); path != "" {
			paths = append(paths, filepath.ToSlash(path))
		}
	}
	return paths, nil
}

func (engine *Engine) writeMechanicalQAReport(ctx context.Context, plan TaskPlan, result speccheck.MechanicalResult) (string, error) {
	// The Git subprocesses this resolves through must die with the QA Run;
	// context.Background() here outlived a cancelled gate.
	evidence, err := engine.resolveQAAuditorEvidence(ctx, plan)
	if err != nil {
		return "", err
	}
	content, err := mechanicalQAReportContent(result, evidence)
	if err != nil {
		return "", err
	}
	reportDir := filepath.Join(plan.Spec.Dir, "qa")
	if err := os.MkdirAll(reportDir, 0o755); err != nil {
		return "", fmt.Errorf("create QA Report directory %q: %w", reportDir, err)
	}
	date := engine.deps.Now().Format("2006-01-02")
	for {
		path, err := nextMechanicalQAReportPath(reportDir, date)
		if err != nil {
			return "", err
		}
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("create QA Report %q: %w", path, err)
		}
		_, writeErr := file.Write(content)
		closeErr := file.Close()
		if writeErr != nil || closeErr != nil {
			return "", fmt.Errorf("write QA Report %q: %w", path, errors.Join(writeErr, closeErr))
		}
		return artifactCommitPath(plan, path), nil
	}
}

func (engine *Engine) resolveQAAuditorEvidence(ctx context.Context, plan TaskPlan) (spec.AuditorEvidence, error) {
	deliveryBase := ""
	if strings.TrimSpace(plan.HeadSHA) != "" {
		base, resolved, err := qaDeliveryBase(ctx, plan)
		if err != nil {
			return spec.AuditorEvidence{}, fmt.Errorf("resolve Delivery Base for auditor evidence: %w", err)
		}
		if resolved {
			deliveryBase = base
		}
	}
	evidence := spec.ResolveAuditorEvidence(ctx, plan.WorkDir, deliveryBase, engine.auditor())
	if commit, err := qaAuditedHead(ctx, plan.WorkDir); err == nil {
		evidence.AuditedCommit = commit
	}
	return evidence, nil
}

func (engine *Engine) publishAuditorStalenessWarning(ctx context.Context, plan TaskPlan, ordinal int, reportPath string, evidence spec.AuditorEvidence) error {
	auditor := auditorEvidenceBinary(evidence)
	state, _ := auditor.CompareToTree(evidence.TreeVersion, evidence.Ancestry)
	if state != app.StalenessStale {
		return nil
	}
	line := auditor.StalenessLine(evidence.TreeVersion, evidence.Ancestry)
	action := auditorStalenessAction(evidence.DeliveryBase)
	return engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
		fmt.Sprintf("Auditor staleness warning for Spec %s.", plan.Spec.Slug),
		map[string]any{
			"phase":             "auditor_staleness",
			"auditor_staleness": line,
			"delivery_base":     evidence.DeliveryBase,
			"action":            action,
			"report":            reportPath,
		},
	)
}

func nextMechanicalQAReportPath(reportDir, date string) (string, error) {
	entries, err := os.ReadDir(reportDir)
	if err != nil {
		return "", fmt.Errorf("read QA Report directory %q: %w", reportDir, err)
	}

	foundSameDate := false
	highestSequence := 0
	for _, entry := range entries {
		reportDate, suffix, ok := mechanicalQAReportDateAndSuffix(entry.Name())
		if !ok {
			continue
		}
		if reportDate > date {
			return "", fmt.Errorf("create QA Report for %s: later-dated QA Report %q already exists", date, filepath.Join(reportDir, entry.Name()))
		}
		if reportDate != date {
			continue
		}
		foundSameDate = true
		if !strings.HasPrefix(suffix, "-") || !mechanicalQAReportDigits(suffix[1:]) {
			continue
		}
		sequence, err := strconv.Atoi(suffix[1:])
		if err != nil || sequence < 0 {
			continue
		}
		if sequence > highestSequence {
			highestSequence = sequence
		}
	}

	if !foundSameDate {
		return filepath.Join(reportDir, fmt.Sprintf("qa-report-%s.md", date)), nil
	}
	if highestSequence == int(^uint(0)>>1) {
		return "", fmt.Errorf("create QA Report for %s: same-day numeric suffixes exhausted", date)
	}
	return filepath.Join(reportDir, fmt.Sprintf("qa-report-%s-%02d.md", date, highestSequence+1)), nil
}

func mechanicalQAReportDateAndSuffix(name string) (date, suffix string, ok bool) {
	const (
		prefix = "qa-report-"
		ext    = ".md"
		layout = "2006-01-02"
	)
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ext) {
		return "", "", false
	}
	rest := strings.TrimSuffix(strings.TrimPrefix(name, prefix), ext)
	if len(rest) < len(layout) {
		return "", "", false
	}
	date = rest[:len(layout)]
	if _, err := time.Parse(layout, date); err != nil {
		return "", "", false
	}
	return date, rest[len(layout):], true
}

func mechanicalQAReportDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

// mechanicalQAReportContent renders the QA Report bytes one mechanical result
// closes with.
//
// A gate whose precondition refused writes the refusal contract internal/spec
// owns instead of a matrix it never built: verdict `fail`,
// `rows_blocked_precondition: 1` beside the three typed counts at zero,
// `precondition_check` and `precondition_reason` naming what refused and why,
// and the single terminal row `| 0 | blocked | precondition |` under
// `## Results`. The mechanical sections stay below it under their own headings,
// where the shape detector reads no rows from them, so the refusal costs the
// report none of the observations the stage already made.
//
// Every path records the Auditing Binary independently from the audited tree;
// the refusal is an added report shape, not a different attribution contract.
func mechanicalQAReportContent(result speccheck.MechanicalResult, evidence spec.AuditorEvidence) ([]byte, error) {
	var mechanical bytes.Buffer
	if err := speccheck.WriteMechanicalResult(&mechanical, result); err != nil {
		return nil, err
	}
	if result.PreconditionRefused {
		var content bytes.Buffer
		if err := spec.WritePreconditionRefusalReport(&content, result.PreconditionRefusal, evidence); err != nil {
			return nil, fmt.Errorf("materialize precondition refusal QA Report: %w", err)
		}
		content.WriteByte('\n')
		content.Write(mechanical.Bytes())
		appendAuditorStalenessWarning(&content, evidence)
		return content.Bytes(), nil
	}

	mechanicalBody := bytes.Replace(mechanical.Bytes(), []byte(speccheck.MechanicalRowsHeading), []byte("## Results\n\n"), 1)
	if bytes.Equal(mechanicalBody, mechanical.Bytes()) {
		return nil, errors.New("materialize mechanical QA Report: mechanical rows table is absent")
	}
	if result.Blocking && len(result.Carried)+len(result.Blocked) == 0 {
		const skipsHeading = "\n## Mechanical skips"
		refusalRow := fmt.Sprintf(
			"| QA-PRECONDITION | fail | mechanical refusal: %s; no other checks executed |\n\n## Mechanical skips",
			mechanicalReportCell(mechanicalRefusalCause(result)),
		)
		withRefusal := bytes.Replace(mechanicalBody, []byte(skipsHeading), []byte(refusalRow), 1)
		if bytes.Equal(withRefusal, mechanicalBody) {
			return nil, errors.New("materialize mechanical QA Report: mechanical skips section is absent")
		}
		mechanicalBody = withRefusal
	}

	var content bytes.Buffer
	content.WriteString("---\n")
	verdict := spec.VerdictPending
	if result.Blocking || len(result.Findings) > 0 || len(result.RepairFailures) > 0 {
		verdict = spec.VerdictFail
	}
	fmt.Fprintf(&content, "verdict: %s\n", verdict)
	if commit := strings.TrimSpace(evidence.AuditedCommit); result.Blocking && commit != "" {
		fmt.Fprintf(&content, "build: %s\n", strconv.Quote(commit))
	}
	auditor := auditorEvidenceBinary(evidence)
	auditorStaleness := auditor.StalenessLine(evidence.TreeVersion, evidence.Ancestry)
	fmt.Fprintf(&content, "auditing_binary: %s\n", strconv.Quote(auditor.String()))
	fmt.Fprintf(&content, "auditor_staleness: %s\n", strconv.Quote(auditorStaleness))
	fmt.Fprintf(&content, "rows_blocked_environment: %d\n", mechanicalBlockedRowCount(mechanicalBody, "environment"))
	fmt.Fprintf(&content, "rows_blocked_finding: %d\n", mechanicalBlockedRowCount(mechanicalBody, "finding"))
	fmt.Fprintf(&content, "rows_blocked_declared: %d\n", mechanicalBlockedRowCount(mechanicalBody, "declared"))
	content.WriteString("---\n\n# QA Report\n\n")
	content.Write(mechanicalBody)
	appendAuditorStalenessWarning(&content, evidence)
	return content.Bytes(), nil
}

func auditorEvidenceBinary(evidence spec.AuditorEvidence) app.AuditingBinary {
	if strings.TrimSpace(evidence.Binary.Version) != "" {
		return evidence.Binary
	}
	return app.Auditor()
}

func appendAuditorStalenessWarning(content *bytes.Buffer, evidence spec.AuditorEvidence) {
	auditor := auditorEvidenceBinary(evidence)
	state, _ := auditor.CompareToTree(evidence.TreeVersion, evidence.Ancestry)
	if state != app.StalenessStale {
		return
	}
	if content.Len() > 0 && content.Bytes()[content.Len()-1] != '\n' {
		content.WriteByte('\n')
	}
	content.WriteString("\n## Auditor staleness warning\n\n")
	fmt.Fprintf(content, "- auditor_staleness: %s\n", auditor.StalenessLine(evidence.TreeVersion, evidence.Ancestry))
	fmt.Fprintf(content, "- action: %s\n", auditorStalenessAction(evidence.DeliveryBase))
}

func auditorStalenessAction(deliveryBase string) string {
	return "rebuild roundfix from delivery base " + strings.TrimSpace(deliveryBase) + " and restart it before the next gate"
}

func mechanicalRefusalCause(result speccheck.MechanicalResult) string {
	causes := make([]string, 0, len(result.RepairFailures)+len(result.Findings))
	for _, failure := range result.RepairFailures {
		cause := strings.TrimSpace(failure.ID)
		if cause == "" {
			cause = "assigned repair"
		}
		if detail := strings.TrimSpace(failure.Detail); detail != "" {
			cause += ": " + detail
		}
		causes = append(causes, cause)
	}
	for _, finding := range result.Findings {
		cause := strings.TrimSpace(finding.Code)
		if detail := strings.TrimSpace(finding.Detail); detail != "" {
			if cause != "" {
				cause += ": "
			}
			cause += detail
		}
		if cause != "" {
			causes = append(causes, cause)
		}
	}
	if len(causes) > 0 {
		return strings.Join(causes, "; ")
	}
	return "mechanical stage blocked without a finding row"
}

func mechanicalReportCell(value string) string {
	return strings.ReplaceAll(strings.Join(strings.Fields(value), " "), "|", "\\|")
}

func mechanicalBlockedRowCount(report []byte, cause string) int {
	count := 0
	for _, table := range spec.ReadQAResults("", report).StatusTables() {
		for column, header := range table.Header {
			if !strings.EqualFold(strings.TrimSpace(header), "Status") {
				continue
			}
			for _, row := range table.Rows {
				if column < len(row.Cells) && strings.HasPrefix(row.Cells[column], "blocked ("+cause+":") {
					count++
				}
			}
			break
		}
	}
	return count
}

// resolveQAPullRequest reports the Open Pull Request fact and whether the
// lookup ran. The second return is the whole point: an empty fact means "none
// is open" only when resolution succeeded, and a failed lookup must never
// reach the gate as a proven absence. Resolution never fails the QA plan.
func (engine *Engine) resolveQAPullRequest(ctx context.Context, workDir string, targetBranch string) (string, bool) {
	targetBranch = strings.TrimSpace(targetBranch)
	if targetBranch == "" {
		return "", false
	}
	runner := engine.deps.GH
	if runner == nil {
		runner = preflight.ExecGHRunner{}
	}
	lookupCtx, cancel := context.WithTimeout(ctx, qaPullRequestLookupTimeout)
	defer cancel()
	output, err := runner.RunGH(
		lookupCtx,
		workDir,
		"pr", "list",
		"--head", targetBranch,
		"--state", "open",
		"--limit", "1",
		"--json", "number,url",
	)
	if err != nil {
		return "", false
	}
	return qaPullRequestFact(output)
}

// qaPullRequestFact parses one `gh pr list` payload. It reports resolution
// success separately from the fact, so unreadable output is an unknown rather
// than a confirmed empty list.
func qaPullRequestFact(output string) (string, bool) {
	var pullRequests []struct {
		Number int    `json:"number"`
		URL    string `json:"url"`
	}
	if err := json.Unmarshal([]byte(output), &pullRequests); err != nil {
		return "", false
	}
	if len(pullRequests) == 0 {
		return "", true
	}
	pullRequest := pullRequests[0]
	repository := pullRequestRepository(pullRequest.URL)
	if pullRequest.Number <= 0 || repository == "" {
		return "", false
	}
	return fmt.Sprintf("#%d (%s)", pullRequest.Number, repository), true
}

func pullRequestRepository(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) < 4 || parts[2] != "pull" {
		return ""
	}
	return strings.Join(parts[:2], "/")
}

// settleQAVerdict settles the QA verdict from the newest QA Report: the
// report's own verdict when readable, missing when no report exists, and
// unreadable when the report exists but its verdict cannot be read
// (ADR 0015). The report path comes back relative to the working tree,
// empty when no report exists. A readable report also returns the shared
// eligibility error so settlement can name why a pass or partial was refused.
func (engine *Engine) settleQAVerdict(
	plan TaskPlan,
	seededAuditingBinary string,
	seededAuditorStaleness string,
	auditorEvidence spec.AuditorEvidence,
	auditedHead string,
) (string, string, bool, error) {
	verdict := ""
	accepted := false
	var eligibilityErr error
	switch report, err := spec.ReadQAReport(plan.Spec.Dir); {
	case err == nil:
		verdict = report.Verdict
		eligibilityErr = spec.QAReportEligibility(plan.Spec.Dir, report)
		if eligibilityErr == nil {
			eligibilityErr = qaSettlementReportEligibility(
				report,
				seededAuditingBinary,
				seededAuditorStaleness,
				auditorEvidence,
				auditedHead,
			)
		}
		accepted = eligibilityErr == nil
	case errors.Is(err, spec.ErrNoQAReport):
		// ReadQAReport already searched the report directory. Preserve that
		// proven absence instead of repeating the same filesystem scan below.
		return qaVerdictMissing, "", false, nil
	default:
		fmt.Fprintf(engine.deps.Progress, "QA Report verdict unreadable: %v\n", err)
		verdict = qaVerdictUnreadable
		eligibilityErr = err
	}
	reportPath := ""
	if newest, err := spec.NewestQAReport(plan.Spec.Dir); err == nil {
		reportPath = newest
		if relative, relErr := filepath.Rel(plan.WorkDir, newest); relErr == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative) {
			reportPath = relative
		}
	}
	return verdict, reportPath, accepted, eligibilityErr
}

func qaSettlementReportEligibility(
	report spec.QAReport,
	seededAuditingBinary string,
	seededAuditorStaleness string,
	auditorEvidence spec.AuditorEvidence,
	auditedHead string,
) error {
	if report.AuditingBinary != "" && report.AuditingBinary != seededAuditingBinary {
		return errors.New("auditor fields are Daemon-owned: auditing_binary differs from the seeded value")
	}
	if report.AuditorStaleness != "" && report.AuditorStaleness != seededAuditorStaleness {
		return errors.New("auditor fields are Daemon-owned: auditor_staleness differs from the seeded value")
	}
	if !auditorEvidence.SelfAudit {
		return nil
	}
	if strings.TrimSpace(report.UserFlowBinary) == "" {
		return errors.New("user_flow_binary is required for a self-audit")
	}
	buildCommit, ok := qaUserFlowBuildCommit(report.UserFlowBinary)
	if !ok {
		return errors.New("user_flow_binary names no valid build commit")
	}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(auditedHead)), strings.ToLower(buildCommit)) {
		return fmt.Errorf("user_flow_binary build commit %q is not a prefix of audited head %q", buildCommit, strings.TrimSpace(auditedHead))
	}
	return nil
}

func qaUserFlowBuildCommit(binary string) (string, bool) {
	open := strings.IndexByte(binary, '(')
	if open < 0 {
		return "", false
	}
	details := binary[open+1:]
	end := len(details)
	if comma := strings.IndexByte(details, ','); comma >= 0 && comma < end {
		end = comma
	}
	if close := strings.IndexByte(details, ')'); close >= 0 && close < end {
		end = close
	}
	commit := strings.TrimSpace(details[:end])
	commit = strings.TrimSpace(strings.TrimSuffix(commit, "-dirty"))
	if len(commit) < 7 {
		return "", false
	}
	for _, char := range commit {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') && (char < 'A' || char > 'F') {
			return "", false
		}
	}
	return commit, true
}

func qaAuditedHead(ctx context.Context, workDir string) (string, error) {
	command := exec.CommandContext(ctx, "git", "-C", workDir, "rev-parse", "HEAD")
	output, err := command.Output()
	if err != nil {
		return "", gitExecStderr(err)
	}
	return strings.TrimSpace(string(output)), nil
}

// commitQAReport creates the QA Report commit from the QA step's snapshot
// diff with the report and qa Task file ensured, so the report, its evidence,
// and gate settlement always ride in their own commit, separate from every
// implementation Task commit (ADR 0015, ADR 0091).
func (engine *Engine) commitQAReport(ctx context.Context, plan TaskPlan, ordinal int, before []string, verificationWindowPaths []string, verdict string, reportPath string, qaTask spec.Task, importedPaths ...string) error {
	if err := ctx.Err(); err != nil {
		if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
			return fmt.Errorf("publish stop event for run %q before the QA Report commit: %w", plan.RunID, errors.Join(err, publishErr))
		}
		return fmt.Errorf("stop run %q before the QA Report commit: %w", plan.RunID, err)
	}
	prepared, err := engine.prepareQAReportCommit(ctx, plan, before, verificationWindowPaths, reportPath, qaTask, importedPaths...)
	if err != nil {
		return err
	}
	return engine.commitPreparedQAReport(ctx, plan, ordinal, verdict, reportPath, qaTask, prepared)
}

type qaReportCommitPreparation struct {
	paths     []string
	dropped   []DroppedStagePath
	formatted bool
}

// prepareQAReportCommit computes the path set once so the pre-settlement scan
// reads exactly the files the QA Report commit will stage.
func (engine *Engine) prepareQAReportCommit(ctx context.Context, plan TaskPlan, before, verificationWindowPaths []string, reportPath string, qaTask spec.Task, importedPaths ...string) (qaReportCommitPreparation, error) {
	after, err := engine.snapshotQAPaths(ctx, plan.WorkDir)
	if err != nil {
		return qaReportCommitPreparation{}, err
	}
	changed := diffSnapshots(before, after)
	if len(verificationWindowPaths) > 0 {
		excluded := make(map[string]struct{}, len(verificationWindowPaths))
		for _, path := range verificationWindowPaths {
			excluded[path] = struct{}{}
		}
		kept := changed[:0]
		for _, path := range changed {
			if _, found := excluded[path]; !found {
				kept = append(kept, path)
			}
		}
		changed = kept
	}
	if strings.TrimSpace(reportPath) != "" {
		changed = ensureCommitPath(changed, reportPath)
	}
	for _, path := range importedPaths {
		changed = ensureCommitPath(changed, path)
	}
	if strings.TrimSpace(qaTask.File) != "" {
		changed = ensureCommitPath(changed, artifactCommitPath(plan, filepath.Join(plan.SpecsRoot, qaTask.File)))
	}
	changed, projectConfigDrops := dropProjectConfigFromCommit(plan.WorkDir, changed, projectConfigNonTaskCommitExclusionReason, false)
	stageable, dropped := FilterStageablePaths(ctx, plan.WorkDir, changed)
	dropped = append(projectConfigDrops, dropped...)
	beforeWithoutProjectConfig, _ := pathsWithoutProjectConfig(plan.WorkDir, before)
	afterWithoutProjectConfig, _ := pathsWithoutProjectConfig(plan.WorkDir, after)
	governedMutation := HasGovernedSnapshotMutation(beforeWithoutProjectConfig, afterWithoutProjectConfig)
	if err := spec.RequireGovernedOperation(plan.Authorization, spec.AuthorizationOperationImplement, governedMutation); err != nil {
		return qaReportCommitPreparation{}, fmt.Errorf("refuse QA Task %s governed mutation: %w", qaTask.ID, err)
	}
	if err := spec.RequireGovernedOperation(plan.Authorization, spec.AuthorizationOperationCommit, governedMutation); err != nil {
		return qaReportCommitPreparation{}, fmt.Errorf("refuse QA Task %s commit: %w", qaTask.ID, err)
	}
	return qaReportCommitPreparation{paths: stageable, dropped: dropped}, nil
}

func (engine *Engine) commitPreparedQAReport(ctx context.Context, plan TaskPlan, ordinal int, verdict, reportPath string, qaTask spec.Task, prepared qaReportCommitPreparation) error {
	if err := ctx.Err(); err != nil {
		if publishErr := engine.publishStop(ctx, plan.RunID, ordinal); publishErr != nil {
			return fmt.Errorf("publish stop event for run %q before the QA Report commit: %w", plan.RunID, errors.Join(err, publishErr))
		}
		return fmt.Errorf("stop run %q before the QA Report commit: %w", plan.RunID, err)
	}
	for _, drop := range prepared.dropped {
		if err := engine.publishDroppedStagePath(ctx, plan.RunID, ordinal, "", "QA Report", drop); err != nil {
			return err
		}
	}
	if len(prepared.paths) == 0 {
		return nil
	}
	if !prepared.formatted {
		if err := engine.formatQADirectory(ctx, plan, ordinal, "commit", prepared.paths, verdict); err != nil {
			return err
		}
	}
	message := QACommitMessage(plan.Spec.Slug, verdict)
	if err := engine.deps.Committer.Commit(ctx, CommitRequest{
		WorkDir: plan.WorkDir,
		Message: message,
		Paths:   prepared.paths,
	}); err != nil {
		return err
	}
	commit, err := qaAuditedHead(ctx, plan.WorkDir)
	if err != nil {
		return err
	}
	subject, _, _ := strings.Cut(message, "\n")
	fmt.Fprintf(engine.deps.Progress, "QA Report commit created: %s\n", subject)
	if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonCommit,
		fmt.Sprintf("QA Report commit created: %s", subject),
		map[string]any{"decision": "created", "task": qaTask.ID, "commit": commit, "report": reportPath, "paths": len(prepared.paths)},
	); err != nil {
		return fmt.Errorf("publish QA commit event for run %q: %w", plan.RunID, err)
	}
	return nil
}

// QACommitMessage is the QA Report commit contract (ADR 0013, ADR 0015):
// `docs: qa report for <slug> (<verdict>)` plus the Roundfix-Spec trailer
// separated from the subject by a blank line per git trailer convention.
func QACommitMessage(slug string, verdict string) string {
	return fmt.Sprintf("docs: qa report for %s (%s)\n\nRoundfix-Spec: %s", slug, verdict, slug)
}

// ensureCommitPath guarantees the settled task file or QA Report rides in
// its own commit even when it was already dirty before the step started
// and the snapshot diff therefore excluded it.
func ensureCommitPath(changed []string, path string) []string {
	for _, existing := range changed {
		if existing == path {
			return changed
		}
	}
	changed = append(changed, path)
	sort.Strings(changed)
	return changed
}

func allTasksCompleted(tasks []spec.Task, statuses map[string]spec.Status) bool {
	for _, task := range tasks {
		if statuses[task.ID] != spec.StatusCompleted {
			return false
		}
	}
	return true
}

func unmetNeeds(task spec.Task, statuses map[string]spec.Status) []string {
	var unmet []string
	for _, need := range task.Needs {
		if statuses[need] != spec.StatusCompleted {
			unmet = append(unmet, need)
		}
	}
	return unmet
}

// publishTaskEvent appends one daemon-owned Run Event for a Task, carrying
// the Task id in the existing per-issue Work Item field with no journal
// schema change. The Batch number is the Task's 1-based execution ordinal,
// or 0 for Tasks that never executed.
func (engine *Engine) publishTaskEvent(ctx context.Context, runID string, ordinal int, taskID string, kind runevent.Kind, summary string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode daemon event payload: %w", err)
	}
	if err := engine.deps.Sink.Publish(ctx, runevent.RunEvent{
		RunID:       runID,
		Batch:       ordinal,
		Source:      runevent.SourceDaemon,
		Kind:        kind,
		ReviewIssue: taskID,
		Summary:     runevent.BoundSummary(summary),
		Time:        engine.deps.Now(),
		Payload:     raw,
	}); err != nil {
		return fmt.Errorf("publish daemon event %s: %w", kind, err)
	}
	return nil
}

func validateTaskPlan(plan TaskPlan) error {
	if plan.Concurrency < 1 {
		return errors.New("task cycle: Task Capacity is required and must be greater than 0")
	}
	if plan.VerificationConcurrency < 1 {
		return errors.New("task cycle: Verification Capacity is required and must be greater than 0")
	}
	required := map[string]string{
		"Run ID":             plan.RunID,
		"Agent Session":      plan.Session.Name,
		"working tree":       plan.WorkDir,
		"Spec Root":          plan.SpecsRoot,
		"Artifact Directory": plan.ArtifactDir,
		"Spec slug":          plan.Spec.Slug,
	}
	for label, value := range required {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("task cycle: %s is required", label)
		}
	}
	if len(plan.Tasks) == 0 {
		return errors.New("task cycle: at least one Task is required")
	}
	if err := ValidatePreconditionRepairs(plan.Authorization, plan.Spec.Slug, plan.Tasks, plan.RepositoryVerification); err != nil {
		return fmt.Errorf("task cycle: %w", err)
	}
	if plan.Concurrency > 1 {
		concurrentRequired := map[string]string{
			"Run Worktree path":   plan.RunWorktree.Path,
			"Run Branch":          plan.RunWorktree.Branch,
			"user checkout root":  plan.RunWorktree.UserRoot,
			"Run Worktree Run ID": plan.RunWorktree.RunID,
		}
		for label, value := range concurrentRequired {
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("task cycle: %s is required when concurrency is greater than 1", label)
			}
		}
	}
	return nil
}

// recordQAEvidenceSnapshots records local reports before QA settlement commits.
func (engine *Engine) recordQAEvidenceSnapshots(ctx context.Context, plan TaskPlan, ordinal int, reportPath, head string) error {
	outcome := "skipped"
	rows := 0
	var recordErr error
	absolute := reportPath
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(plan.WorkDir, absolute)
	}
	relative, relErr := filepath.Rel(plan.WorkDir, absolute)
	if reportPath != "" && relErr == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		record, err := speccheck.RecordEvidenceSnapshots(ctx, plan.WorkDir, absolute, head)
		recordErr = err
		rows = len(record.Rows)
		outcome = "none"
		if rows > 0 {
			outcome = "recorded"
		}
		if err != nil {
			outcome = "error"
		}
	}
	if ctx.Err() != nil {
		if err := engine.publishStop(ctx, plan.RunID, ordinal); err != nil {
			return fmt.Errorf("publish stop during QA evidence snapshots: %w", errors.Join(ctx.Err(), err))
		}
		return fmt.Errorf("stop during QA evidence snapshots: %w", ctx.Err())
	}
	errorText := ""
	if recordErr != nil {
		errorText = terminalReasonLine(recordErr.Error())
	}
	if err := engine.publishDaemonEvent(ctx, plan.RunID, ordinal, runevent.KindDaemonQA,
		fmt.Sprintf("QA evidence snapshots %s for Spec %s.", outcome, plan.Spec.Slug),
		map[string]any{"phase": "evidence_snapshots", "outcome": outcome, "head": head, "rows": rows, "report": reportPath, "error": errorText},
	); err != nil {
		return fmt.Errorf("publish QA evidence snapshots: %w", err)
	}
	var fileErr *speccheck.EvidenceReportFileError
	if errors.As(recordErr, &fileErr) {
		return fmt.Errorf("record QA evidence snapshots: %w", recordErr)
	}
	return nil
}
