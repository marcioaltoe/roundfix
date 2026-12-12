package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	roundconfig "roundfix/internal/config"
	"roundfix/internal/runcause"
	"roundfix/internal/runevent"
	"roundfix/internal/spec"
	"roundfix/internal/store"
)

// VerificationRerunResult describes a verification-only attempt on kept work.
// An empty Verdict means the kept work cannot be proved by a rerun, so the
// caller takes the ordinary retry.
type VerificationRerunResult struct {
	Verdict     string
	Environment bool
	Commit      string
}

type verificationRerunStore interface {
	Run(context.Context, string) (store.Run, bool, error)
	RunEventsOfKinds(context.Context, string, ...runevent.Kind) ([]store.JournalEvent, error)
}

// RerunTaskVerification proves the kept work without opening an Agent Session
// or consuming a Verification Feedback repair turn. The caller owns eligibility.
func (engine *Engine) RerunTaskVerification(ctx context.Context, runID, taskID string) (VerificationRerunResult, error) {
	result := VerificationRerunResult{}
	records, ok := engine.deps.Runs.(verificationRerunStore)
	if !ok {
		return result, fmt.Errorf("verification rerun: Run store cannot read kept Runs")
	}
	run, found, err := records.Run(ctx, runID)
	if err != nil {
		return result, fmt.Errorf("read verification rerun Run: %w", err)
	}
	if !found {
		return result, fmt.Errorf("verification rerun: Run %q not found", runID)
	}
	info, err := os.Stat(run.WorkDir)
	if err != nil {
		return result, fmt.Errorf("read kept Run Worktree: %w", err)
	}
	if !info.IsDir() {
		return result, fmt.Errorf("kept Run Worktree is not a directory: %s", run.WorkDir)
	}
	loaded, err := roundconfig.Load(roundconfig.LoadOptions{HomeDir: engine.deps.HomeDir, WorkDir: run.WorkDir})
	if err != nil {
		return result, fmt.Errorf("load verification rerun configuration: %w", err)
	}
	// Keep per-call capacity wiring local to this rerun.
	local := *engine
	if local.deps.MachineVerification == nil {
		local.deps.MachineVerification = rerunMachineGate{home: loaded.HomeDir, repository: run.RepositoryRoot, capacity: loaded.Config.Runs.MaxVerifying}
	}
	engine = &local
	root, err := roundconfig.ResolveSpecsRoot(loaded, run.WorkDir)
	if err != nil {
		return result, err
	}
	graph, err := spec.LoadForRecovery(root.Path, run.SpecSlug)
	if err != nil {
		return result, fmt.Errorf("load verification rerun Spec: %w", err)
	}
	var task spec.Task
	ordinal := 0
	for i, candidate := range graph.Tasks {
		if candidate.ID == taskID {
			task = candidate
			ordinal = i + 1
			break
		}
	}
	if ordinal == 0 {
		return result, fmt.Errorf("verification rerun: Task %q not found", taskID)
	}
	events, err := records.RunEventsOfKinds(ctx, runID, runevent.KindDaemonVerification)
	if err != nil {
		return result, fmt.Errorf("read verification attempts: %w", err)
	}
	attempt := 1
	for _, event := range events {
		var payload struct {
			Task    string `json:"task"`
			Attempt int    `json:"attempt"`
		}
		if err := json.Unmarshal(event.Event.Payload, &payload); err != nil {
			return result, fmt.Errorf("read verification attempt: %w", err)
		}
		if (event.Event.ReviewIssue == taskID || payload.Task == taskID) && payload.Attempt >= attempt {
			attempt = payload.Attempt + 1
		}
	}
	head, err := qaAuditedHead(ctx, run.WorkDir)
	if err != nil {
		return result, fmt.Errorf("read kept work head: %w", err)
	}
	plan := TaskPlan{RunID: runID, WorkDir: run.WorkDir, SpecsRoot: root.Path, ArtifactDir: run.ArtifactDir, Spec: graph.Spec,
		VerificationConcurrency: loaded.Config.Verification.Concurrency, FormatCommand: loaded.Config.Verification.Format,
		RepositoryVerification: loaded.Config.Defaults.Verification, verificationRerun: true,
		verificationGate: newVerificationGate(loaded.Config.Verification.Concurrency),
		Authorization:    spec.ReadSpecAuthorization(ctx, run.WorkDir, root.Path, run.SpecSlug, head),
	}
	// The same condition as an ordinary Run enables the Spec Consistency and
	// authorization settlement checks. The kept work has no clean start to
	// measure, so every refusing finding counts against the rerun.
	for _, candidate := range graph.Tasks {
		if TaskIsQAGate(candidate) {
			plan.settlementChecks = true
			plan.specConsistencyBaseline = map[string]struct{}{}
			break
		}
	}
	if plan.ArtifactDir == "" {
		return result, fmt.Errorf("verification rerun: kept Run has no Artifact Directory")
	}
	// Kept dirty work is the output being proved, so it belongs in settlement.
	before := []string(nil)
	retryUsed := true // A rerun adds neither a temporary retry nor a repair turn.
	outcome, err := engine.verifyTaskWithRepository(ctx, plan, taskWithRequiredRepositoryVerification(task, plan.RepositoryVerification), ordinal, attempt, &retryUsed, plan.RepositoryVerification, before)
	if err != nil {
		return result, err
	}
	if outcome.Failure != "" {
		result.Verdict = "failed"
		result.Environment, err = rerunEnvironmentFailure(run, loaded.HomeDir, outcome)
		return result, err
	}
	preparation, err := engine.prepareTaskCommit(ctx, plan, task, before)
	if err != nil {
		return result, err
	}
	// Only the Task's own work proves anything; a Task file alone would let the
	// status change satisfy the commit check with nothing verified behind it.
	taskFile := artifactCommitPath(plan, filepath.Join(plan.SpecsRoot, task.File))
	if !slices.ContainsFunc(preparation.stageable, func(path string) bool { return path != taskFile }) {
		return VerificationRerunResult{}, nil
	}
	for _, drop := range preparation.dropped {
		if drop.Lost {
			return result, fmt.Errorf("verification rerun: %s", lostStagePathsFailureReason([]DroppedStagePath{drop}))
		}
	}
	for _, operation := range []spec.AuthorizationOperation{spec.AuthorizationOperationImplement, spec.AuthorizationOperationCommit} {
		if err := spec.RequireGovernedOperation(plan.Authorization, operation, preparation.governedMutation); err != nil {
			return result, err
		}
	}
	if err := engine.settleTask(ctx, plan, task, ordinal, spec.StatusCompleted, ""); err != nil {
		return result, err
	}
	if err := engine.commitTask(ctx, plan, task, ordinal, preparation); err != nil {
		return result, err
	}
	result.Commit, err = qaAuditedHead(ctx, plan.WorkDir)
	if err != nil {
		return result, err
	}
	if result.Commit == head {
		return result, fmt.Errorf("verification rerun: settlement created no commit")
	}
	result.Verdict = "passed"
	return result, nil
}

func rerunEnvironmentFailure(run store.Run, homeDir string, outcome verificationAttemptOutcome) (bool, error) {
	table, err := runcause.Load()
	if err != nil {
		return false, fmt.Errorf("load verification cause signatures: %w", err)
	}
	failures := outcome.CommandFailures
	if len(failures) == 0 && outcome.CommandFailure != nil {
		failures = []verificationAttemptFailure{{CommandFailure: outcome.CommandFailure}}
	}
	if len(failures) == 0 || outcome.UnknownCause != nil {
		return false, nil
	}
	for _, failure := range failures {
		command := failure.CommandFailure
		if command == nil {
			return false, nil
		}
		// A refused settlement check is a finding about the work, never the machine.
		if strings.HasPrefix(command.Command, "settlement check: ") {
			return false, nil
		}
		if outcome.TemporaryFailure != nil && outcome.TemporaryFailure.CommandFailure != nil && outcome.TemporaryFailure.CommandFailure.Command == command.Command {
			continue
		}
		diagnostic, found, err := runcause.ReadDiagnosticTail(run, homeDir, command.OutputPath, table.DiagnosticTailBytes)
		if err != nil {
			return false, fmt.Errorf("read rerun diagnostic: %w", err)
		}
		if !found {
			return false, nil
		} // Missing evidence never establishes an environment cause.
		class, _, _ := table.Classify(runcause.Evidence{Diagnostic: diagnostic, Command: command.Command})
		if class != "environment" {
			return false, nil
		}
	}
	return true, nil
}

// rerunMachineGate uses the same ticketed machine capacity as ordinary Runs.
type rerunMachineGate struct {
	home, repository string
	capacity         int
}

func (gate rerunMachineGate) Acquire(ctx context.Context, holder store.MachineVerificationHolder, onWait func(store.MachineVerificationWait)) (func(), error) {
	holder.Repository = gate.repository
	lease, err := store.AcquireMachineVerification(ctx, gate.home, holder, gate.capacity, onWait)
	if err != nil {
		return nil, err
	}
	return func() { _ = lease.Release() }, nil
}
