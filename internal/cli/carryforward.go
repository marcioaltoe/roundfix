package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	roundconfig "roundfix/internal/config"
	"roundfix/internal/spec"
	"roundfix/internal/store"
	runworktree "roundfix/internal/worktree"
)

const (
	carryForwardReadyAction     = "would carry forward with --carry-forward"
	carryForwardCompletedAction = "already completed; nothing to carry"
)

const carryForwardHooksDirectoryPrefix = "roundfix-carry-forward-hooks-"

// specCarryForward is what one prior Run would hand back to the checkout.
type specCarryForward struct {
	Run        store.Run
	Candidates []spec.CarryForward
}

// carriable counts the candidates that passed every proof.
func (result specCarryForward) carriable() int {
	count := 0
	for _, candidate := range result.Candidates {
		if candidate.Action == carryForwardReadyAction {
			count++
		}
	}
	return count
}

// wouldCarry reports whether carry-forward would accept the complete set.
func (result specCarryForward) wouldCarry() bool {
	if result.carriable() == 0 {
		return false
	}
	for _, candidate := range result.Candidates {
		if strings.TrimSpace(candidate.RefusalReason) != "" {
			return false
		}
	}
	return true
}

// inspectSpecCarryForwards reports, per prior terminal Run of one Spec in this
// repository, what carry-forward would do. Runs whose Run Worktree is no
// longer present are skipped rather than failing the inspection.
func inspectSpecCarryForwards(
	ctx context.Context,
	runStore *store.Store,
	repository string,
	resolvedSpecsRoot roundconfig.SpecsRoot,
	specSlug string,
) ([]specCarryForward, error) {
	runs, err := runStore.ListRuns(ctx, store.ListRunsQuery{
		GitRoot: repository,
		States:  store.StatesTerminal,
	})
	if err != nil {
		return nil, fmt.Errorf("list prior Runs for Spec %q carry-forward: %w", specSlug, err)
	}
	acceptedOutcomes := runworktree.CarryForwardAcceptedOutcomes()
	selected := make([]store.Run, 0, len(runs))
	for _, run := range runs {
		if run.Kind != store.KindImplement ||
			strings.TrimSpace(run.SpecSlug) != strings.TrimSpace(specSlug) ||
			!slices.Contains(acceptedOutcomes, run.State) {
			continue
		}
		present, err := carryForwardRunWorktreePresent(run)
		if err != nil {
			return nil, err
		}
		if !present {
			continue
		}
		selected = append(selected, run)
	}
	_, taskEvidence, err := loadReconcileTaskCoverage(ctx, runStore, selected)
	if err != nil {
		return nil, err
	}
	results := make([]specCarryForward, 0, len(selected))
	for _, run := range selected {
		candidates, err := inspectCarryForwards(
			ctx,
			repository,
			resolvedSpecsRoot,
			reconcileRunSelection{
				selected:     []store.Run{run},
				taskEvidence: taskEvidence,
			},
		)
		if err != nil {
			return nil, err
		}
		results = append(results, specCarryForward{Run: run, Candidates: candidates})
	}
	return results, nil
}

func carryForwardRunWorktreePresent(run store.Run) (bool, error) {
	if strings.TrimSpace(run.WorkDir) == "" {
		return false, nil
	}
	if _, err := os.Stat(run.WorkDir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("inspect carry-forward Run %q Worktree %q: %w", run.ID, run.WorkDir, err)
	}
	return true, nil
}

func inspectCarryForwards(
	ctx context.Context,
	repository string,
	resolvedSpecsRoot roundconfig.SpecsRoot,
	runs reconcileRunSelection,
) ([]spec.CarryForward, error) {
	repoSpecsRoot, ok := repositoryRelativePath(repository, resolvedSpecsRoot.Path)
	if !ok {
		return nil, fmt.Errorf("carry-forward Specs Root %q is outside repository %q", resolvedSpecsRoot.Path, repository)
	}
	repoSpecsRoot = filepath.ToSlash(repoSpecsRoot)
	acceptedOutcomes := runworktree.CarryForwardAcceptedOutcomes()
	carried := make([]spec.CarryForward, 0)
	for _, run := range runs.selected {
		if !slices.Contains(acceptedOutcomes, run.State) && !runs.qaOnlyFailed[run.ID] && !runs.verificationRerun[run.ID] {
			continue
		}
		if strings.TrimSpace(run.WorkDir) == "" {
			return nil, fmt.Errorf("inspect carry-forward Run %q: recorded Run Worktree is missing", run.ID)
		}
		sourceSpecsRoot := specsRootForWorkDir(resolvedSpecsRoot, repository, run.WorkDir)
		graph, err := spec.Load(sourceSpecsRoot, run.SpecSlug)
		if err != nil {
			return nil, fmt.Errorf("load Run %q Spec %q: %w", run.ID, run.SpecSlug, err)
		}
		completedTasks, err := completedCarryForwardTasks(resolvedSpecsRoot.Path, run.SpecSlug)
		if err != nil {
			return nil, fmt.Errorf("load target Spec %q for Run %q carry-forward: %w", run.SpecSlug, run.ID, err)
		}
		commitsByTask, integrationOrder, err := carryForwardTaskCommits(ctx, run)
		if err != nil {
			return nil, err
		}
		evidence := runs.taskEvidence[run.ID]
		checkoutHead, err := reconcileGitText(ctx, repository, "rev-parse", "HEAD")
		if err != nil {
			return nil, fmt.Errorf("read checkout HEAD for Run %q carry-forward proof: %w", run.ID, err)
		}
		stagingWorktree, cleanup, err := createCarryForwardStaging(ctx, repository, checkoutHead, "")
		if err != nil {
			return nil, err
		}
		runCarried, inspectErr := inspectCarryForwardsForRun(
			ctx,
			stagingWorktree,
			repoSpecsRoot,
			run,
			graph,
			commitsByTask,
			integrationOrder,
			evidence,
			completedTasks,
		)
		cleanupErr := cleanup()
		if inspectErr != nil || cleanupErr != nil {
			return nil, errors.Join(inspectErr, cleanupErr)
		}
		carried = append(carried, runCarried...)
	}
	return carried, nil
}

func completedCarryForwardTasks(specsRoot string, specSlug string) (map[string]bool, error) {
	completed := make(map[string]bool)
	specDir := filepath.Join(specsRoot, specSlug)
	if _, err := os.Stat(specDir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return completed, nil
		}
		return nil, err
	}
	graph, err := spec.Load(specsRoot, specSlug)
	if err != nil {
		return nil, err
	}
	for _, task := range graph.Tasks {
		if task.Status == spec.StatusCompleted {
			completed[task.ID] = true
		}
	}
	return completed, nil
}

func inspectCarryForwardsForRun(
	ctx context.Context,
	stagingWorktree string,
	repoSpecsRoot string,
	run store.Run,
	graph *spec.Graph,
	commitsByTask map[string][]string,
	integrationOrder []string,
	evidence map[string]reconcileTaskEvidence,
	completedTasks map[string]bool,
) ([]spec.CarryForward, error) {
	tasksByID := make(map[string]spec.Task, len(graph.Tasks))
	for _, task := range graph.Tasks {
		tasksByID[task.ID] = task
	}
	orderedTasks := make([]spec.Task, 0, len(graph.Tasks))
	seen := make(map[string]bool, len(graph.Tasks))
	for _, taskID := range integrationOrder {
		task, exists := tasksByID[taskID]
		if !exists || seen[taskID] || !evidence[taskID].settledCompleted {
			continue
		}
		orderedTasks = append(orderedTasks, task)
		seen[taskID] = true
	}
	// A settled-completed Task without a settlement commit has no position in
	// the Run's history. Keep its existing refusal after the ordered Tasks,
	// retaining Task Graph order among all such Tasks.
	for _, task := range graph.Tasks {
		if seen[task.ID] || !evidence[task.ID].settledCompleted {
			continue
		}
		orderedTasks = append(orderedTasks, task)
		seen[task.ID] = true
	}

	carried := make([]spec.CarryForward, 0, len(orderedTasks))
	remainingTasks := make([]spec.Task, 0, len(orderedTasks))
	for _, task := range orderedTasks {
		if !completedTasks[task.ID] {
			remainingTasks = append(remainingTasks, task)
			continue
		}
		candidate := spec.CarryForward{
			TaskID:        task.ID,
			RunID:         run.ID,
			TaskFile:      filepath.ToSlash(filepath.Join(repoSpecsRoot, task.File)),
			MovedInputs:   []string{},
			AmendedInputs: []string{},
			Action:        carryForwardCompletedAction,
		}
		if taskCommits := commitsByTask[task.ID]; len(taskCommits) == 1 {
			candidate.Commit = taskCommits[0]
		}
		carried = append(carried, candidate)
	}
	for index, task := range remainingTasks {
		taskEvidence := evidence[task.ID]
		candidate := spec.CarryForward{
			TaskID:        task.ID,
			RunID:         run.ID,
			TaskFile:      filepath.ToSlash(filepath.Join(repoSpecsRoot, task.File)),
			MovedInputs:   []string{},
			AmendedInputs: []string{},
		}
		if !taskEvidence.verificationPassed {
			candidate.Action = "refuse"
			candidate.RefusalReason = fmt.Sprintf("Task %s has no passing Verification verdict in Run %s", task.ID, run.ID)
			carried = append(carried, candidate)
			continue
		}
		taskCommits := commitsByTask[task.ID]
		if len(taskCommits) != 1 {
			candidate.Action = "refuse"
			candidate.RefusalReason = fmt.Sprintf("Task %s has %d settlement commits in Run %s; expected exactly one", task.ID, len(taskCommits), run.ID)
			carried = append(carried, candidate)
			continue
		}
		candidate.Commit = taskCommits[0]
		if err := inspectCarryForwardCandidate(ctx, stagingWorktree, &candidate); err != nil {
			candidate.Action = "refuse"
			candidate.RefusalReason = err.Error()
			carried = append(carried, candidate)
			continue
		}
		if candidate.InputsMoved {
			candidate.Action = "refuse"
			candidate.RefusalReason = fmt.Sprintf(
				"Task %s declared input(s) moved: %s",
				task.ID,
				strings.Join(candidate.MovedInputs, ", "),
			)
		} else {
			candidate.Action = carryForwardReadyAction
			if stageErr := stageCarryForwardCandidate(ctx, stagingWorktree, candidate); stageErr != nil {
				// Only a commit that will not apply is this Task's own fault,
				// and only that is reported as its refusal. Provenance,
				// staging, and amend failures are Roundfix failing at its own
				// bookkeeping on work that applied cleanly; calling those a
				// refusal would tell the caller the Task is unfit when the
				// tool is.
				var conflict carryForwardConflictError
				if !errors.As(stageErr, &conflict) {
					return nil, fmt.Errorf("stage Task %s while proving serial carry-forward: %w", task.ID, stageErr)
				}
				candidate.Action = "refuse"
				candidate.RefusalReason = stageErr.Error()
				if abortErr := abortCarryForwardStaging(ctx, stagingWorktree); abortErr != nil {
					// Surfaced in the reason rather than returned: a failed
					// abort must not outrank the conflict that is the finding.
					candidate.RefusalReason += fmt.Sprintf("; aborting the staged cherry-pick also failed: %v", abortErr)
				}
				carried = append(carried, candidate)
				carried = append(carried, unstagedCarryForwards(repoSpecsRoot, run, remainingTasks[index+1:], evidence, task.ID)...)
				return carried, nil
			}
		}
		carried = append(carried, candidate)
	}
	return carried, nil
}

// carryForwardConflictError marks a settlement commit that will not apply to
// the staged state. That is a property of the Task's own work, so it is
// reported as that Task's refusal. Every other staging failure is Roundfix
// failing at its own bookkeeping over work that applied cleanly, and stays an
// operational error.
type carryForwardConflictError struct {
	TaskID string
	Commit string
	Paths  []string
	Err    error
}

func (err carryForwardConflictError) Error() string {
	return fmt.Sprintf(
		"Task %s settlement commit %s does not apply to the staged carry-forward state; conflicting path(s): %s",
		err.TaskID,
		err.Commit,
		strings.Join(err.Paths, ", "),
	)
}

func (err carryForwardConflictError) Unwrap() error { return err.Err }

// carryForwardConflictingPaths lists the unmerged paths a failed cherry-pick
// left behind. A non-empty list is what proves the failure was a conflict
// rather than an operational one.
func carryForwardConflictingPaths(ctx context.Context, workDir string) ([]string, error) {
	output, err := reconcileGitText(ctx, workDir, "diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil, fmt.Errorf("list carry-forward conflicting paths: %w", err)
	}
	paths := make([]string, 0)
	for _, line := range strings.Split(output, "\n") {
		if path := strings.TrimSpace(line); path != "" {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths, nil
}

// abortCarryForwardStaging clears the in-progress cherry-pick so nothing is
// left half-applied in the staging Worktree. Its failure is returned rather
// than swallowed, but the caller records it beside the conflict instead of
// returning it, so a failed abort never outranks the finding.
func abortCarryForwardStaging(ctx context.Context, stagingWorktree string) error {
	if _, err := carryForwardStagingGitRaw(ctx, stagingWorktree, "cherry-pick", "--abort"); err != nil {
		return fmt.Errorf("abort carry-forward staging cherry-pick: %w", err)
	}
	return nil
}

// unstagedCarryForwards records the Tasks whose proofs were never evaluated
// because an earlier Task in the same set could not be staged. Declared inputs
// are proved against the accumulating staged carries, so a set that stops
// staging has no baseline left to judge the rest against. Saying that is
// honest; inventing a verdict from a baseline that was never built is not.
func unstagedCarryForwards(
	repoSpecsRoot string,
	run store.Run,
	remaining []spec.Task,
	evidence map[string]reconcileTaskEvidence,
	blockingTaskID string,
) []spec.CarryForward {
	entries := make([]spec.CarryForward, 0, len(remaining))
	for _, task := range remaining {
		if !evidence[task.ID].settledCompleted {
			continue
		}
		entries = append(entries, spec.CarryForward{
			TaskID:        task.ID,
			RunID:         run.ID,
			TaskFile:      filepath.ToSlash(filepath.Join(repoSpecsRoot, task.File)),
			MovedInputs:   []string{},
			AmendedInputs: []string{},
			Action:        "refuse",
			RefusalReason: fmt.Sprintf(
				"Task %s was not evaluated: Task %s could not be staged, so the set has no baseline to prove it against",
				task.ID,
				blockingTaskID,
			),
		})
	}
	return entries
}

func createCarryForwardStaging(
	ctx context.Context,
	repository string,
	checkoutHead string,
	parent string,
) (string, func() error, error) {
	staging, err := runworktree.AddCarryForwardStaging(ctx, repository, checkoutHead, parent)
	if err != nil {
		return "", nil, err
	}
	cleanup := func() error {
		return staging.Remove(context.Background())
	}
	checkoutPatch, err := reconcileGitRaw(ctx, repository, "diff", "--binary", "--full-index", "HEAD", "--")
	if err != nil {
		return "", nil, errors.Join(fmt.Errorf("read checkout changes for carry-forward staging: %w", err), cleanup())
	}
	if len(checkoutPatch) > 0 {
		if _, err := reconcileGitRawInput(ctx, staging.Worktree, checkoutPatch, "apply", "--binary", "--whitespace=nowarn", "-"); err != nil {
			return "", nil, errors.Join(fmt.Errorf("apply checkout changes to carry-forward staging Worktree: %w", err), cleanup())
		}
	}
	return staging.Worktree, cleanup, nil
}

func stageCarryForwardCandidate(ctx context.Context, stagingWorktree string, candidate spec.CarryForward) error {
	if _, err := carryForwardStagingGitRaw(ctx, stagingWorktree, "cherry-pick", candidate.Commit); err != nil {
		staged := fmt.Errorf("stage Task %s settlement commit %s: %w", candidate.TaskID, candidate.Commit, err)
		if ctx.Err() != nil {
			return staged
		}
		// A cherry-pick exits non-zero for a conflict and for every
		// operational reason too — a bad object, a broken index, a killed
		// process. Unmerged paths are what tell the two apart, which is the
		// same signal Task integration already uses.
		conflicting, pathsErr := carryForwardConflictingPaths(ctx, stagingWorktree)
		if pathsErr != nil {
			return errors.Join(staged, pathsErr)
		}
		if len(conflicting) == 0 {
			return staged
		}
		return carryForwardConflictError{
			TaskID: candidate.TaskID,
			Commit: candidate.Commit,
			Paths:  conflicting,
			Err:    err,
		}
	}
	taskPath := filepath.Join(stagingWorktree, filepath.FromSlash(candidate.TaskFile))
	if err := spec.RecordCarryForward(taskPath, candidate.RunID, candidate.Commit); err != nil {
		return fmt.Errorf("record Task %s carry-forward provenance: %w", candidate.TaskID, err)
	}
	if _, err := reconcileGitRaw(ctx, stagingWorktree, "add", "--", candidate.TaskFile); err != nil {
		return fmt.Errorf("stage Task %s carry-forward provenance: %w", candidate.TaskID, err)
	}
	if _, err := carryForwardStagingGitRaw(ctx, stagingWorktree, "commit", "--amend", "--no-edit"); err != nil {
		return fmt.Errorf("amend Task %s carry-forward provenance: %w", candidate.TaskID, err)
	}
	return nil
}

func carryForwardStagingGitRaw(
	ctx context.Context,
	stagingWorktree string,
	args ...string,
) (output []byte, returnErr error) {
	hooksDirectory, err := os.MkdirTemp(commandDependenciesForContext(ctx).tempDir(), carryForwardHooksDirectoryPrefix)
	if err != nil {
		return nil, fmt.Errorf("create empty carry-forward hooks directory: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(hooksDirectory); err != nil {
			returnErr = errors.Join(returnErr, fmt.Errorf("remove empty carry-forward hooks directory: %w", err))
		}
	}()

	gitArgs := append([]string{"-c", "core.hooksPath=" + hooksDirectory}, args...)
	return reconcileGitRaw(ctx, stagingWorktree, gitArgs...)
}

func carryForwardTaskCommits(ctx context.Context, run store.Run) (map[string][]string, []string, error) {
	if strings.TrimSpace(run.HeadSHA) == "" {
		return nil, nil, fmt.Errorf("Run %q has no recorded starting commit", run.ID)
	}
	output, err := reconcileGitText(ctx, run.WorkDir, "rev-list", "--reverse", run.HeadSHA+"..HEAD")
	if err != nil {
		return nil, nil, fmt.Errorf("list settlement commits for Run %q: %w", run.ID, err)
	}
	commits := make(map[string][]string)
	integrationOrder := make([]string, 0)
	for _, commit := range strings.Fields(output) {
		message, err := reconcileGitText(ctx, run.WorkDir, "show", "-s", "--format=%B", commit)
		if err != nil {
			return nil, nil, fmt.Errorf("read Run %q commit %s: %w", run.ID, commit, err)
		}
		if gitTrailerValue(message, "Roundfix-Spec") != run.SpecSlug {
			continue
		}
		taskID := gitTrailerValue(message, "Roundfix-Task")
		if taskID == "" {
			continue
		}
		if len(commits[taskID]) == 0 {
			integrationOrder = append(integrationOrder, taskID)
		}
		commits[taskID] = append(commits[taskID], commit)
	}
	return commits, integrationOrder, nil
}

func gitTrailerValue(message string, key string) string {
	prefix := strings.ToLower(strings.TrimSpace(key)) + ":"
	lines := strings.Split(message, "\n")
	for index := len(lines) - 1; index >= 0; index-- {
		line := strings.TrimSpace(lines[index])
		if strings.HasPrefix(strings.ToLower(line), prefix) {
			return strings.TrimSpace(line[len(prefix):])
		}
	}
	return ""
}

func inspectCarryForwardCandidate(ctx context.Context, stagingWorktree string, candidate *spec.CarryForward) error {
	if candidate == nil {
		return errors.New("carry-forward candidate is required")
	}
	changed, err := reconcileGitText(ctx, stagingWorktree, "diff-tree", "--no-commit-id", "--name-only", "-r", candidate.Commit)
	if err != nil {
		return fmt.Errorf("inspect Task %s settlement commit %s: %w", candidate.TaskID, candidate.Commit, err)
	}
	if !lineSet(changed)[candidate.TaskFile] {
		return fmt.Errorf("Task %s settlement commit %s does not contain %s", candidate.TaskID, candidate.Commit, candidate.TaskFile)
	}
	committedTask, found, err := reconcileGitBlob(ctx, stagingWorktree, candidate.Commit, candidate.TaskFile)
	if err != nil {
		return fmt.Errorf("read Task %s from settlement commit %s: %w", candidate.TaskID, candidate.Commit, err)
	}
	if !found {
		return fmt.Errorf("Task %s settlement commit %s does not contain %s", candidate.TaskID, candidate.Commit, candidate.TaskFile)
	}
	status, err := spec.CarryForwardStatus(candidate.TaskFile, committedTask)
	if err != nil {
		return fmt.Errorf("read Task %s status from settlement commit %s: %w", candidate.TaskID, candidate.Commit, err)
	}
	if status != spec.StatusCompleted {
		return fmt.Errorf("Task %s settlement commit %s records status %q, not completed", candidate.TaskID, candidate.Commit, status)
	}
	parent, err := reconcileGitText(ctx, stagingWorktree, "rev-parse", candidate.Commit+"^")
	if err != nil {
		return fmt.Errorf("resolve Task %s settlement parent: %w", candidate.TaskID, err)
	}
	parentTask, found, err := reconcileGitBlob(ctx, stagingWorktree, parent, candidate.TaskFile)
	if err != nil {
		return fmt.Errorf("read Task %s declared inputs from %s: %w", candidate.TaskID, parent, err)
	}
	if !found {
		return fmt.Errorf("Task %s input file %s is absent from settlement parent %s", candidate.TaskID, candidate.TaskFile, parent)
	}
	inputs, err := spec.CarryForwardInputs(filepath.Dir(candidate.TaskFile), candidate.TaskFile, parentTask)
	if err != nil {
		return fmt.Errorf("read Task %s declared inputs: %w", candidate.TaskID, err)
	}
	moved := make([]string, 0)
	amended := make([]string, 0)
	for _, input := range inputs {
		parentInput, existed, err := reconcileGitBlob(ctx, stagingWorktree, parent, input)
		if err != nil {
			return fmt.Errorf("read Task %s input %s from %s: %w", candidate.TaskID, input, parent, err)
		}
		if !existed {
			continue
		}
		if carryForwardPathCrossesSymlink(stagingWorktree, input) {
			moved = append(moved, input)
			continue
		}
		changed, err := reconcileGitInputChanged(ctx, stagingWorktree, parent, input)
		if err != nil {
			return fmt.Errorf("compare Task %s input %s against %s: %w", candidate.TaskID, input, parent, err)
		}
		if !changed {
			continue
		}
		// Only the three planning files in this Task's own Spec can be
		// amended without moving its contract. Both bindings use the Task
		// declaration that the settled implementation actually received.
		if filepath.Dir(input) == filepath.Dir(candidate.TaskFile) &&
			slices.Contains([]string{"_prd.md", "_techspec.md", "_tasks.md"}, filepath.Base(input)) {
			before, wholeBefore, err := spec.PlanningBinding(input, parentInput, candidate.TaskID, parentTask)
			if err != nil {
				return fmt.Errorf("read Task %s planning binding in %s at %s: %w", candidate.TaskID, input, parent, err)
			}
			if !wholeBefore {
				targetInput, err := os.ReadFile(filepath.Join(stagingWorktree, filepath.FromSlash(input)))
				if err != nil && !errors.Is(err, os.ErrNotExist) {
					return fmt.Errorf("read Task %s staged planning input %s: %w", candidate.TaskID, input, err)
				}
				if err == nil {
					after, wholeAfter, err := spec.PlanningBinding(input, targetInput, candidate.TaskID, parentTask)
					if err != nil {
						return fmt.Errorf("read Task %s staged planning binding in %s: %w", candidate.TaskID, input, err)
					}
					if !wholeAfter && before == after {
						amended = append(amended, input)
						continue
					}
				}
			}
		}
		moved = append(moved, input)
	}
	slices.Sort(moved)
	slices.Sort(amended)
	candidate.AmendedInputs = amended
	candidate.MovedInputs = moved
	candidate.InputsMoved = len(moved) > 0
	return nil
}

func lineSet(output string) map[string]bool {
	set := make(map[string]bool)
	for _, line := range strings.Split(output, "\n") {
		line = filepath.ToSlash(strings.TrimSpace(line))
		if line != "" {
			set[line] = true
		}
	}
	return set
}

func carryForwardPathCrossesSymlink(repository string, relative string) bool {
	current := filepath.Clean(repository)
	for _, part := range strings.Split(filepath.FromSlash(relative), string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			return false
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return true
		}
	}
	return false
}

func carryForwardRefusalReason(candidates []spec.CarryForward) string {
	if len(candidates) == 0 {
		return "Run has no Tasks with completed settlement evidence"
	}
	refusals := make([]string, 0)
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate.RefusalReason) != "" {
			refusals = append(refusals, candidate.RefusalReason)
		}
	}
	if len(refusals) == 0 {
		return ""
	}
	return "carry-forward refused the whole set: " + strings.Join(refusals, "; ")
}

func carryForwardAmendments(
	ctx context.Context,
	repository string,
	run store.Run,
	candidates []spec.CarryForward,
) ([]string, bool, error) {
	movedInputs := make([]string, 0)
	seenInputs := make(map[string]bool)
	refusals := 0
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate.RefusalReason) == "" {
			continue
		}
		refusals++
		if !candidate.InputsMoved || len(candidate.MovedInputs) == 0 {
			return nil, false, nil
		}
		candidateInputs := 0
		for _, input := range candidate.MovedInputs {
			input = filepath.ToSlash(strings.TrimSpace(input))
			if input == "" {
				continue
			}
			candidateInputs++
			if !seenInputs[input] {
				seenInputs[input] = true
				movedInputs = append(movedInputs, input)
			}
		}
		if candidateInputs == 0 {
			return nil, false, nil
		}
	}
	if refusals == 0 {
		return nil, false, nil
	}
	sort.Strings(movedInputs)

	head := strings.TrimSpace(run.HeadSHA)
	if head == "" {
		return nil, false, nil
	}
	if _, err := reconcileGitRaw(ctx, repository, "rev-parse", "--verify", "--quiet", head+"^{commit}"); err != nil {
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		return nil, false, nil
	}

	args := []string{
		"log",
		"--reverse",
		"--format=%H%x1f%(trailers:key=Roundfix-Task,valueonly,unfold)",
		head + "..HEAD",
		"--",
	}
	args = append(args, movedInputs...)
	output, err := reconcileGitText(ctx, repository, args...)
	if err != nil {
		return nil, false, fmt.Errorf("list carry-forward amending commits: %w", err)
	}
	if output == "" {
		return nil, false, nil
	}

	amendments := make([]string, 0)
	for _, line := range strings.Split(output, "\n") {
		commit, taskTrailer, found := strings.Cut(line, "\x1f")
		if !found || strings.TrimSpace(commit) == "" {
			return nil, false, fmt.Errorf("parse carry-forward amending commit %q", line)
		}
		if strings.TrimSpace(taskTrailer) != "" {
			return nil, false, nil
		}
		amendments = append(amendments, strings.TrimSpace(commit))
	}
	if len(amendments) == 0 {
		return nil, false, nil
	}
	return amendments, true, nil
}

func reconcileGitBlob(ctx context.Context, workDir string, revision string, path string) ([]byte, bool, error) {
	path = filepath.ToSlash(path)
	listing, err := reconcileGitRaw(ctx, workDir, "ls-tree", "-z", revision, "--", path)
	if err != nil {
		return nil, false, err
	}
	if len(listing) == 0 {
		return nil, false, nil
	}
	content, err := reconcileGitRaw(ctx, workDir, "show", revision+":"+path)
	if err != nil {
		return nil, false, err
	}
	return content, true, nil
}

// reconcileGitInputChanged reports whether the working-tree bytes for path
// differ from the bytes recorded at revision, applying Git's conversion rules
// (core.autocrlf, text/eol, and clean/smudge filters) rather than comparing raw
// bytes. A difference is reported as changed; nonexistent inputs and
// symlink-crossing paths are handled by the caller. Exit 1 from git diff means
// the path differs; any other Git error is returned.
func reconcileGitInputChanged(ctx context.Context, workDir string, revision string, path string) (bool, error) {
	output, err := reconcileGitRawDiff(ctx, workDir, "diff", "--quiet", revision, "--", filepath.ToSlash(path))
	if err != nil {
		return false, err
	}
	return output, nil
}

// reconcileGitRawDiff runs a git subcommand and maps a nonzero exit to a diff
// result without failing the whole helper: exit 1 signals a difference, other
// errors carry the diagnostic.
func reconcileGitRawDiff(ctx context.Context, workDir string, args ...string) (bool, error) {
	commandArgs := append([]string{"-c", "core.fsmonitor=false", "-c", "commit.gpgSign=false"}, args...)
	command := exec.CommandContext(ctx, "git", commandArgs...)
	command.Dir = workDir
	command.Env = append(commandDependenciesForContext(ctx).environ(), "GIT_TERMINAL_PROMPT=0")
	output, err := command.CombinedOutput()
	if err == nil {
		return false, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return true, nil
	}
	diagnostic := strings.TrimSpace(string(output))
	if diagnostic == "" {
		return false, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return false, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, diagnostic)
}
