package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	roundconfig "roundfix/internal/config"
	"roundfix/internal/runcause"
	"roundfix/internal/runevent"
	"roundfix/internal/spec"
	"roundfix/internal/speccheck"
	"roundfix/internal/store"
	runworktree "roundfix/internal/worktree"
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
	events, err := records.RunEventsOfKinds(ctx, runID, runevent.KindDaemonVerification, runevent.KindDaemonTask)
	if err != nil {
		return result, fmt.Errorf("read verification attempts: %w", err)
	}
	var digest *string
	attempt := 1
	for _, event := range events {
		var payload struct {
			Task    string  `json:"task"`
			Attempt int     `json:"attempt"`
			Phase   string  `json:"phase"`
			Digest  *string `json:"work_digest"`
		}
		if err := json.Unmarshal(event.Event.Payload, &payload); err != nil {
			return result, fmt.Errorf("read verification attempt: %w", err)
		}
		if event.Event.ReviewIssue != taskID && payload.Task != taskID {
			continue
		}
		if event.Event.Kind == runevent.KindDaemonTask && payload.Phase == "settled" {
			digest = payload.Digest
		} else if event.Event.Kind == runevent.KindDaemonVerification && payload.Attempt >= attempt {
			attempt = payload.Attempt + 1
		}
	}
	head, err := qaAuditedHead(ctx, run.WorkDir)
	if err != nil {
		return result, fmt.Errorf("read kept work head: %w", err)
	}
	// The audit resolves the delivery target from the Run's start, as an
	// ordinary settlement does.
	runHead := strings.TrimSpace(run.HeadSHA)
	if runHead == "" {
		runHead = head
	}
	plan := TaskPlan{RunID: runID, WorkDir: run.WorkDir, SpecsRoot: root.Path, ArtifactDir: run.ArtifactDir, Spec: graph.Spec, HeadSHA: runHead,
		VerificationConcurrency: loaded.Config.Verification.Concurrency, FormatCommand: loaded.Config.Verification.Format,
		RepositoryVerification: loaded.Config.Defaults.Verification, verificationRerun: true,
		verificationGate: newVerificationGate(loaded.Config.Verification.Concurrency),
		Authorization:    spec.ReadSpecAuthorization(ctx, run.WorkDir, root.Path, run.SpecSlug, head),
	}
	// The same condition as an ordinary Run enables the Spec Consistency and
	// authorization settlement checks.
	if slices.ContainsFunc(graph.Tasks, TaskIsQAGate) {
		plan.settlementChecks = true
		baseline, err := engine.rerunSpecConsistencyBaseline(ctx, plan, head)
		if err != nil {
			fmt.Fprintf(engine.deps.Progress, "Verification rerun of Task %s is not possible: %v\n", taskID, err)
			return VerificationRerunResult{}, nil
		}
		plan.specConsistencyBaseline = baseline
	}
	if plan.ArtifactDir == "" {
		return result, fmt.Errorf("verification rerun: kept Run has no Artifact Directory")
	}
	// A failed Task leaves its status and Result dirty even without work.
	// Keep every sibling Task file outside both settlement checks and staging.
	var before []string
	for _, sibling := range graph.Tasks {
		if sibling.ID != taskID {
			before = append(before, filepath.ToSlash(artifactCommitPath(plan, filepath.Join(plan.SpecsRoot, sibling.File))))
		}
	}
	taskFile := filepath.ToSlash(artifactCommitPath(plan, filepath.Join(plan.SpecsRoot, task.File)))
	dirty, err := engine.deps.Worktree.Snapshot(ctx, plan.WorkDir)
	if err != nil {
		return result, fmt.Errorf("snapshot kept work: %w", err)
	}
	if digest != nil {
		work := diffSnapshots(append(slices.Clone(before), taskFile), dirty)
		current, err := rerunWorkDigest(ctx, plan.WorkDir, work)
		if err != nil {
			fmt.Fprintf(engine.deps.Progress, "Verification rerun of Task %s cannot prove its kept work: %v\n", taskID, err)
			return result, nil
		}
		if *digest == "" || current != *digest {
			return result, nil
		}
	} else if slices.ContainsFunc(dirty, func(path string) bool { return slices.Contains(before, path) }) {
		// Older settlements cannot prove who last edited a shared path.
		return result, nil
	}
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
	if !slices.ContainsFunc(preparation.stageable, func(path string) bool { return filepath.ToSlash(path) != taskFile }) {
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
	allowed := slices.Clone(preparation.stageable)
	for i, path := range allowed {
		allowed[i] = filepath.ToSlash(path)
	}
	// The committer commits the whole index, including previously staged paths.
	staged, err := runGitOutput(ctx, plan.WorkDir, "diff", "--cached", "--no-renames", "--name-only", "-z")
	if err != nil {
		return result, fmt.Errorf("inspect kept index: %w", err)
	}
	for path := range strings.SplitSeq(staged, "\x00") {
		if path != "" && !slices.Contains(allowed, path) {
			return result, nil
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

// rerunWorkDigest binds the newly dirty paths (including deletions) to their
// modes and contents. A private index lets Git hash files and symlink targets
// without staging anything in the Run or writing blobs to its object store.
func rerunWorkDigest(ctx context.Context, dir string, paths []string) (digest string, err error) {
	files, err := expandUntrackedCommitDirectories(ctx, dir, paths)
	if err != nil {
		return "", err
	}
	slices.Sort(files)
	names := strings.Join(files, "\x00") + "\x00"
	tmp, err := os.MkdirTemp("", "roundfix-kept-work-")
	if err != nil {
		return "", fmt.Errorf("create temporary index directory: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(tmp)) }()
	git := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir, "-c", "core.fsmonitor=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(tmp, "index"))
		return cmd
	}
	update := git("update-index", "--add", "--remove", "--info-only", "-z", "--stdin")
	update.Stdin = strings.NewReader(names)
	if err := update.Run(); err != nil {
		return "", fmt.Errorf("hash kept work: %w", err)
	}
	index, err := git("ls-files", "--stage", "-z").Output()
	if err != nil {
		return "", fmt.Errorf("read kept work hashes: %w", err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(append([]byte(names), index...))), nil
}

// rerunSpecConsistencyBaseline reads the refusing findings of the committed
// head, the tree the Task started from before its Agent turn, so the rerun
// filters the same findings an ordinary settlement records as its baseline.
func (engine *Engine) rerunSpecConsistencyBaseline(ctx context.Context, plan TaskPlan, head string) (baseline map[string]struct{}, err error) {
	dir, err := os.MkdirTemp("", "roundfix-rerun-baseline-")
	if err != nil {
		return nil, fmt.Errorf("create Spec Consistency baseline directory: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	tree := filepath.Join(dir, "head")
	if err := runworktree.AddDetachedWorktree(ctx, plan.WorkDir, tree, head); err != nil {
		return nil, fmt.Errorf("check out the kept head for the Spec Consistency baseline: %w", err)
	}
	defer func() {
		if removeErr := runworktree.RemoveWorktreeForce(context.WithoutCancel(ctx), plan.WorkDir, tree); removeErr != nil {
			err = errors.Join(err, fmt.Errorf("remove Spec Consistency baseline checkout: %w", removeErr))
		}
	}()
	findings, err := engine.deps.SettlementChecker.RefusingFindings(specsRootForTaskWorkDir(plan, tree), tree, plan.Spec.Slug)
	if err != nil {
		return nil, fmt.Errorf("read Spec Consistency baseline: %w", err)
	}
	baseline = make(map[string]struct{}, len(findings))
	for _, finding := range findings {
		baseline[speccheck.RefusalReason(finding)] = struct{}{}
	}
	return baseline, nil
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
		if err != nil || !found {
			return false, nil
		} // Missing or unreadable evidence never establishes an environment cause.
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
