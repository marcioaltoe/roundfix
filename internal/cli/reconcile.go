package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"roundfix/internal/app"
	roundconfig "roundfix/internal/config"
	"roundfix/internal/daemon"
	"roundfix/internal/runevent"
	"roundfix/internal/spec"
	"roundfix/internal/store"
	runworktree "roundfix/internal/worktree"
)

const reconcileSchemaVersion = "roundfix-reconcile/v1"

type reconcileOptions struct {
	runID             string
	apply             bool
	discardSuperseded bool
	discardDirty      string
	carryForward      bool
	format            string
}

type reconcileProcessController interface {
	InspectTree(context.Context, int, string) ([]int, error)
	TerminateTreeAndWait(context.Context, int, string) ([]store.TerminationOutcome, error)
}

type reconcileResult struct {
	RunID             string   `json:"runId"`
	Outcome           string   `json:"outcome"`
	Classification    string   `json:"classification"`
	RunBranch         string   `json:"runBranch"`
	RunHead           string   `json:"runHead"`
	TargetBranch      string   `json:"targetBranch"`
	TargetHead        string   `json:"targetHead"`
	Worktree          string   `json:"worktree"`
	SupersedingReport string   `json:"supersedingReport"`
	Evidence          string   `json:"evidence"`
	Action            string   `json:"action"`
	RefusalReason     string   `json:"refusalReason"`
	DiscardPaths      []string `json:"discardPaths,omitempty"`

	inspected   runworktree.RunWorktreeReconciliation
	disposition daemon.BranchDisposition
}

type reconcileSummary struct {
	Total               int `json:"total"`
	Safe                int `json:"safe"`
	Superseded          int `json:"superseded"`
	Unintegrated        int `json:"unintegrated"`
	Dirty               int `json:"dirty"`
	Unknown             int `json:"unknown"`
	Released            int `json:"released"`
	Applied             int `json:"applied"`
	Preserved           int `json:"preserved"`
	OperationalFailures int `json:"operationalFailures"`
}

type reconcileReport struct {
	SchemaVersion            string                   `json:"schemaVersion"`
	Mode                     string                   `json:"mode"`
	Repository               string                   `json:"repository"`
	ApplyCommand             string                   `json:"applyCommand"`
	Results                  []reconcileResult        `json:"results"`
	Runs                     []reconcileResult        `json:"runs"`
	Summary                  reconcileSummary         `json:"summary"`
	ProcessCandidates        []reconcileDebrisResult  `json:"processCandidates"`
	RunBranchCandidates      []reconcileDebrisResult  `json:"runBranchCandidates"`
	StagingCandidates        []reconcileDebrisResult  `json:"stagingCandidates"`
	ItemBranchCandidates     *[]reconcileDebrisResult `json:"itemBranchCandidates,omitempty"`
	EmptyDirectoryCandidates []reconcileDebrisResult  `json:"emptyDirectoryCandidates,omitempty"`
	PreservedCandidates      []reconcileDebrisResult  `json:"preservedCandidates"`
	DebrisSummary            reconcileDebrisSummary   `json:"debrisSummary"`
	CarryForwards            []spec.CarryForward      `json:"carryForwards"`
	DiscardDirtyDigest       string                   `json:"discardDirtyDigest,omitempty"`
	DiscardDirtyCommand      string                   `json:"discardDirtyCommand,omitempty"`
}

type reconcileDebrisResult struct {
	Kind              string `json:"kind"`
	ItemBranch        string `json:"itemBranch,omitempty"`
	Head              string `json:"head,omitempty"`
	RunID             string `json:"runId"`
	Outcome           string `json:"outcome"`
	OwnerPID          int    `json:"ownerPid"`
	ProcessIDs        []int  `json:"processIds"`
	RunBranch         string `json:"runBranch"`
	TargetBranch      string `json:"targetBranch"`
	Worktree          string `json:"worktree"`
	SpecSlug          string `json:"specSlug"`
	SupersedingReport string `json:"supersedingReport"`
	Proof             string `json:"proof"`
	Action            string `json:"action"`
	RefusalReason     string `json:"refusalReason"`

	run            store.Run
	classification runworktree.BranchSetClassification
	staging        runworktree.StagingCandidate
	itemBranch     runworktree.ItemBranchReconciliation
}

type reconcileDebrisSummary struct {
	ProcessCandidates       int `json:"processCandidates"`
	RunBranchCandidates     int `json:"runBranchCandidates"`
	StagingCandidates       int `json:"stagingCandidates"`
	Preserved               int `json:"preserved"`
	ProcessesApplied        int `json:"processesApplied"`
	RunOwnerRecordsReleased int `json:"runOwnerRecordsReleased"`
	RunBranchesApplied      int `json:"runBranchesApplied"`
	StagingApplied          int `json:"stagingApplied"`
	ItemBranchCandidates    int `json:"itemBranchCandidates"`
	ItemBranchesApplied     int `json:"itemBranchesApplied"`
	EmptyDirectoriesRemoved int `json:"emptyDirectoriesRemoved,omitempty"`
}

type reconcileRunSelection struct {
	verificationRerun map[string]bool // Passed reruns of ended Failed Runs, selected by the queue owner.
	qaOnlyFailed      map[string]bool // Set only by Delivery Retry.
	selected          []store.Run
	all               []store.Run
	coverage          []daemon.RunTaskCoverage
	taskEvidence      map[string]map[string]reconcileTaskEvidence
	mergedHeads       []runworktree.MergedHead
	liveItemBranches  []string
	worktreeLocation  string
}

type reconcileTaskEvidence struct {
	verificationPassed bool
	settledCompleted   bool
}

func runReconcileCommand(ctx context.Context, args []string, stdout, stderr io.Writer, environment commandEnvironment) int {
	if commandWantsHelp(args) {
		fmt.Fprint(stdout, commandUsage("reconcile"))
		return exitOK
	}
	opts, err := parseReconcileOptions(args)
	if err != nil {
		printReconcileValidationFailure(err, stderr)
		return exitPreflight
	}

	loaded, err := loadCommandConfig(environment, stderr)
	if err != nil {
		printReconcileValidationFailure(err, stderr)
		return exitPreflight
	}
	repository := strings.TrimSpace(loaded.GitRoot)
	if repository == "" {
		printReconcileValidationFailure(
			validationError{message: "reconcile requires running inside a Git repository"},
			stderr,
		)
		return exitPreflight
	}
	repository, err = filepath.EvalSymlinks(repository)
	if err != nil {
		printReconcileOperationalFailure(
			fmt.Errorf("resolve current Git repository %q: %w", loaded.GitRoot, err),
			reconcileRetryCommand(opts.runID),
			stderr,
		)
		return exitRunFailed
	}

	runs, err := loadReconcileRuns(ctx, loaded.HomeDir, repository, loaded.GitRoot, opts.runID)
	if err != nil {
		var invalid validationError
		if errors.As(err, &invalid) {
			printReconcileValidationFailure(err, stderr)
			return exitPreflight
		}
		printReconcileOperationalFailure(err, reconcileRetryCommand(opts.runID), stderr)
		return exitRunFailed
	}

	runs.worktreeLocation = loaded.Config.Worktree.Location
	report := inspectReconcileRuns(ctx, repository, opts, runs)
	if opts.discardDirty != "" {
		if report.DiscardDirtyDigest == "" {
			printReconcileValidationFailure(validationError{message: "no ended Run has dirty leftovers a Dirty Discard can remove; run roundfix reconcile to see why each dirty Run is kept"}, stderr)
			return exitPreflight
		}
		if opts.discardDirty != report.DiscardDirtyDigest {
			printReconcileValidationFailure(validationError{message: fmt.Sprintf("the Dirty Discard set changed: confirmed digest %s, current digest %s; run roundfix reconcile and confirm the digest it prints", opts.discardDirty, report.DiscardDirtyDigest)}, stderr)
			return exitPreflight
		}
	}
	if opts.carryForward {
		applyReconcileStaging(ctx, repository, &report)
		if report.Summary.OperationalFailures > 0 {
			if err := printReconcileReport(stdout, opts.format, report); err != nil {
				printReconcileOperationalFailure(
					fmt.Errorf("write reconciliation report: %w", err),
					reconcileRetryCommand(opts.runID),
					stderr,
				)
				return exitRunFailed
			}
			printReconcileOperationalFailure(
				fmt.Errorf("%d reconciliation operation(s) failed", report.Summary.OperationalFailures),
				reconcileRetryCommand(opts.runID),
				stderr,
			)
			return exitRunFailed
		}
	}
	carryForwardRefusal := ""
	carryForwardAcceptedOutcomes := runworktree.CarryForwardAcceptedOutcomes()
	if opts.carryForward && len(runs.selected) != 1 {
		carryForwardRefusal = fmt.Sprintf(
			"Run %q could not be selected; carry-forward accepts one Run with outcome %s",
			opts.runID,
			strings.Join(carryForwardAcceptedOutcomes, " or "),
		)
	} else if opts.carryForward && !slices.Contains(carryForwardAcceptedOutcomes, runs.selected[0].State) {
		carryForwardRefusal = fmt.Sprintf(
			"Run %q has outcome %s; carry-forward accepts outcomes %s",
			opts.runID,
			runs.selected[0].State,
			strings.Join(carryForwardAcceptedOutcomes, " and "),
		)
	}
	resolvedSpecsRoot, resolveSpecsErr := roundconfig.ResolveSpecsRoot(loaded, repository)
	if resolveSpecsErr != nil {
		if opts.carryForward {
			printReconcileOperationalFailure(
				fmt.Errorf("resolve Specs Root for carry-forward: %w", resolveSpecsErr),
				reconcileRetryCommand(opts.runID),
				stderr,
			)
			return exitRunFailed
		}
	} else if !resolvedSpecsRoot.External {
		if carryForwardRefusal == "" {
			carryForwards, inspectErr := inspectCarryForwards(ctx, repository, resolvedSpecsRoot, runs)
			if inspectErr != nil {
				if opts.carryForward {
					printReconcileOperationalFailure(inspectErr, reconcileRetryCommand(opts.runID), stderr)
					return exitRunFailed
				}
			} else {
				report.CarryForwards = carryForwards
			}
		}
	} else if opts.carryForward && carryForwardRefusal == "" {
		carryForwardRefusal = "carry-forward requires a repository-local Specs Root"
	}
	if opts.carryForward && carryForwardRefusal == "" {
		carryForwardRefusal = carryForwardRefusalReason(report.CarryForwards)
		if carryForwardRefusal == "" {
			if err := applyCarryForwards(ctx, repository, report.CarryForwards); err != nil {
				for index := range report.CarryForwards {
					if report.CarryForwards[index].Action != carryForwardReadyAction {
						continue
					}
					report.CarryForwards[index].Action = "preserve"
					report.CarryForwards[index].RefusalReason = err.Error()
				}
				report.Summary.OperationalFailures++
			} else {
				for index := range report.CarryForwards {
					if report.CarryForwards[index].Action != carryForwardReadyAction {
						continue
					}
					report.CarryForwards[index].Action = "carried forward"
				}
			}
		}
	}
	discardRefusals := 0
	if opts.discardSuperseded || opts.discardDirty != "" {
		artifactRoot, resolveErr := roundconfig.ResolveArtifactDirectory(
			loaded.Config.Defaults.ArtifactDir,
			repository,
			loaded.HomeDir,
		)
		if resolveErr != nil {
			printReconcileOperationalFailure(
				fmt.Errorf("resolve Artifact Root for branch disposition records: %w", resolveErr),
				reconcileRetryCommand(opts.runID),
				stderr,
			)
			return exitRunFailed
		}
		if opts.discardDirty != "" {
			discardDirtyReconcileResults(ctx, artifactRoot, &report)
		} else {
			discardRefusals = discardSupersededReconcileResults(ctx, artifactRoot, &report)
		}
	}
	if opts.apply && (report.Summary.Safe+report.Summary.Superseded > 0 ||
		len(report.ProcessCandidates) > 0 || len(report.RunBranchCandidates) > 0 ||
		len(report.StagingCandidates) > 0 || report.DebrisSummary.ItemBranchCandidates > 0) {
		applyReconcileReport(ctx, loaded.HomeDir, opts, &report)
	}
	if opts.apply && opts.runID == "" {
		applyReconcileEmptyDirectories(runs.worktreeLocation, &report)
	}
	if err := printReconcileReport(stdout, opts.format, report); err != nil {
		printReconcileOperationalFailure(
			fmt.Errorf("write reconciliation report: %w", err),
			reconcileRetryCommand(opts.runID),
			stderr,
		)
		return exitRunFailed
	}
	if report.Summary.OperationalFailures > 0 {
		printReconcileOperationalFailure(
			fmt.Errorf("%d reconciliation operation(s) failed", report.Summary.OperationalFailures),
			reconcileRetryCommand(opts.runID),
			stderr,
		)
		return exitRunFailed
	}
	if discardRefusals > 0 {
		printReconcileValidationFailure(
			validationError{message: fmt.Sprintf("%d Run Branch disposition(s) could not be proven superseded", discardRefusals)},
			stderr,
		)
		return exitPreflight
	}
	if carryForwardRefusal != "" {
		printReconcileValidationFailure(validationError{message: carryForwardRefusal}, stderr)
		return exitPreflight
	}
	return exitOK
}

func parseReconcileOptions(args []string) (reconcileOptions, error) {
	opts := reconcileOptions{format: "text"}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--apply":
			opts.apply = true
		case arg == "--discard-superseded":
			opts.discardSuperseded = true
		case arg == "--discard-dirty":
			if index+1 >= len(args) || strings.HasPrefix(args[index+1], "--") {
				return opts, validationError{message: "flag needs an argument: --discard-dirty"}
			}
			index++
			opts.discardDirty = args[index]
			if !validDirtyDiscardDigest(opts.discardDirty) {
				return opts, validationError{message: "--discard-dirty needs the 64-character digest that roundfix reconcile prints"}
			}
		case strings.HasPrefix(arg, "--discard-dirty="):
			opts.discardDirty = strings.TrimPrefix(arg, "--discard-dirty=")
			if !validDirtyDiscardDigest(opts.discardDirty) {
				return opts, validationError{message: "--discard-dirty needs the 64-character digest that roundfix reconcile prints"}
			}
		case arg == "--carry-forward":
			opts.carryForward = true
		case arg == "--format":
			if index+1 >= len(args) {
				return opts, validationError{message: "flag needs an argument: --format"}
			}
			index++
			opts.format = strings.TrimSpace(args[index])
		case strings.HasPrefix(arg, "--format="):
			opts.format = strings.TrimSpace(strings.TrimPrefix(arg, "--format="))
		case strings.HasPrefix(arg, "-"):
			return opts, validationError{message: fmt.Sprintf("unknown flag %q", arg)}
		default:
			if opts.runID != "" {
				return opts, validationError{message: fmt.Sprintf("unexpected argument %q", arg)}
			}
			opts.runID = strings.TrimSpace(arg)
			if opts.runID == "" {
				return opts, validationError{message: "Run ID cannot be empty"}
			}
		}
	}
	if opts.format != "text" && opts.format != "json" {
		return opts, validationError{
			message: fmt.Sprintf("unknown --format %q; use text or json", opts.format),
		}
	}
	mutationModes := 0
	for _, enabled := range []bool{opts.apply, opts.discardSuperseded, opts.discardDirty != "", opts.carryForward} {
		if enabled {
			mutationModes++
		}
	}
	if mutationModes > 1 {
		return opts, validationError{message: "--apply, --discard-superseded, --discard-dirty, and --carry-forward are mutually exclusive"}
	}
	if opts.carryForward && opts.runID == "" {
		return opts, validationError{message: "--carry-forward requires one Run ID"}
	}
	return opts, nil
}

func loadReconcileRuns(
	ctx context.Context,
	homeDir string,
	repository string,
	loadedRepository string,
	runID string,
) (reconcileRunSelection, error) {
	reader, err := store.OpenReader(ctx, homeDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if runID == "" {
				return reconcileRunSelection{selected: []store.Run{}, all: []store.Run{}}, nil
			}
			return reconcileRunSelection{}, validationError{message: fmt.Sprintf("Run %q does not exist", runID)}
		}
		return reconcileRunSelection{}, fmt.Errorf("open Run Database for reconciliation: %w", err)
	}
	defer func() {
		_ = reader.Close()
	}()
	mergedHeads, err := loadDeliveryMergedHeads(ctx, reader, loadedRepository)
	if err != nil {
		return reconcileRunSelection{}, err
	}

	if runID != "" {
		run, found, err := reader.Run(ctx, runID)
		if err != nil {
			return reconcileRunSelection{}, fmt.Errorf("read Run %q for reconciliation: %w", runID, err)
		}
		if !found {
			return reconcileRunSelection{}, validationError{message: fmt.Sprintf("Run %q does not exist", runID)}
		}
		if run.Kind != store.KindImplement {
			return reconcileRunSelection{}, validationError{
				message: fmt.Sprintf("Run %q is a review Run; reconcile accepts only terminal spec Runs", runID),
			}
		}
		if !store.IsTerminalState(run.State) {
			return reconcileRunSelection{}, validationError{
				message: fmt.Sprintf("Run %q is Active; stop it before reconciliation", runID),
			}
		}
		if !sameRepository(run, repository) {
			return reconcileRunSelection{}, validationError{
				message: fmt.Sprintf(
					"Run %q belongs to repository %q, not current repository %q",
					runID,
					run.GitRoot,
					repository,
				),
			}
		}
	}

	runs, err := reader.ListRuns(ctx, store.ListRunsQuery{
		GitRoot: repository,
		States:  store.StatesAll,
	})
	if err != nil {
		return reconcileRunSelection{}, fmt.Errorf("list Runs for reconciliation: %w", err)
	}
	all := make([]store.Run, 0, len(runs))
	selected := make([]store.Run, 0, len(runs))
	for _, run := range runs {
		if run.Kind != store.KindImplement {
			continue
		}
		// ListRuns has already proven repository membership from the recorded
		// key. Use the live checkout for Git inspection because the checkout
		// that created a terminal Run may have been removed intentionally.
		run.GitRoot = repository
		all = append(all, run)
		if store.IsTerminalState(run.State) && (runID == "" || run.ID == runID) {
			selected = append(selected, run)
		}
	}
	var liveItemBranches []string
	if runID == "" {
		liveItemBranches, err = loadLiveItemBranches(ctx, reader, loadedRepository)
		if err != nil {
			return reconcileRunSelection{}, err
		}
	}
	coverage, taskEvidence, err := loadReconcileTaskCoverage(ctx, reader, all)
	if err != nil {
		return reconcileRunSelection{}, err
	}
	return reconcileRunSelection{
		selected:         selected,
		all:              all,
		coverage:         coverage,
		taskEvidence:     taskEvidence,
		mergedHeads:      mergedHeads,
		liveItemBranches: liveItemBranches,
	}, nil
}

func loadReconcileTaskCoverage(
	ctx context.Context,
	reader *store.Store,
	runs []store.Run,
) ([]daemon.RunTaskCoverage, map[string]map[string]reconcileTaskEvidence, error) {
	const pageSize = 256
	coverage := make([]daemon.RunTaskCoverage, 0, len(runs))
	evidenceByRun := make(map[string]map[string]reconcileTaskEvidence, len(runs))
	for _, run := range runs {
		evidence := make(map[string]reconcileTaskEvidence)
		var cursor int64
		for {
			entries, err := reader.RunEventsAfter(ctx, run.ID, cursor, pageSize)
			if err != nil {
				return nil, nil, fmt.Errorf("read Task coverage for later Run %q: %w", run.ID, err)
			}
			for _, entry := range entries {
				cursor = entry.Cursor
				if entry.Event.Kind != runevent.KindDaemonTask && entry.Event.Kind != runevent.KindDaemonVerification {
					continue
				}
				var payload struct {
					Task    string `json:"task"`
					Phase   string `json:"phase"`
					Status  string `json:"status"`
					Verdict string `json:"verdict"`
				}
				if err := json.Unmarshal(entry.Event.Payload, &payload); err != nil {
					return nil, nil, fmt.Errorf("decode Task coverage event %d for later Run %q: %w", entry.Cursor, run.ID, err)
				}
				taskID := strings.TrimSpace(payload.Task)
				if taskID == "" {
					taskID = strings.TrimSpace(entry.Event.ReviewIssue)
				}
				if taskID == "" {
					continue
				}
				taskEvidence := evidence[taskID]
				if entry.Event.Kind == runevent.KindDaemonTask && payload.Phase == "settled" && payload.Status == "completed" {
					taskEvidence.settledCompleted = true
				}
				if entry.Event.Kind == runevent.KindDaemonVerification &&
					payload.Phase == string(runevent.VerificationPhaseVerdict) &&
					payload.Verdict == string(runevent.VerificationVerdictPassed) {
					taskEvidence.verificationPassed = true
				}
				evidence[taskID] = taskEvidence
			}
			if len(entries) < pageSize {
				break
			}
		}
		tasks := make([]string, 0, len(evidence))
		for taskID, taskEvidence := range evidence {
			if taskEvidence.settledCompleted {
				tasks = append(tasks, taskID)
			}
		}
		slices.Sort(tasks)
		coverage = append(coverage, daemon.RunTaskCoverage{Run: run, CompletedTasks: tasks})
		evidenceByRun[run.ID] = evidence
	}
	return coverage, evidenceByRun, nil
}

func applyCarryForwards(ctx context.Context, repository string, candidates []spec.CarryForward) (returnErr error) {
	ready := make([]spec.CarryForward, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.Action == carryForwardReadyAction {
			ready = append(ready, candidate)
		}
	}
	if len(ready) == 0 {
		return nil
	}
	status, err := reconcileGitText(ctx, repository, "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil {
		return fmt.Errorf("inspect checkout before carry-forward: %w", err)
	}
	if strings.TrimSpace(status) != "" {
		return errors.New("checkout changed after carry-forward proof; commit, stash, or discard its changes and retry")
	}
	checkoutHead, err := reconcileGitText(ctx, repository, "rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("read checkout HEAD before carry-forward: %w", err)
	}
	stagingWorktree, cleanup, err := createCarryForwardStaging(ctx, repository, checkoutHead, "")
	if err != nil {
		return err
	}
	defer func() {
		returnErr = errors.Join(returnErr, cleanup())
	}()

	for _, candidate := range ready {
		if err := stageCarryForwardCandidate(ctx, stagingWorktree, candidate); err != nil {
			return err
		}
	}
	stagedHead, err := reconcileGitText(ctx, stagingWorktree, "rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("read staged carry-forward HEAD: %w", err)
	}
	currentHead, err := reconcileGitText(ctx, repository, "rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("re-read checkout HEAD before carry-forward: %w", err)
	}
	if currentHead != checkoutHead {
		return fmt.Errorf("checkout HEAD moved from %s to %s during carry-forward proof", checkoutHead, currentHead)
	}
	status, err = reconcileGitText(ctx, repository, "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil {
		return fmt.Errorf("re-inspect checkout before carry-forward: %w", err)
	}
	if strings.TrimSpace(status) != "" {
		return errors.New("checkout changed during carry-forward proof; no Task was carried")
	}
	if _, err := reconcileGitRaw(ctx, repository, "merge", "--ff-only", stagedHead); err != nil {
		return fmt.Errorf("fast-forward checkout with carried Tasks: %w", err)
	}
	return nil
}

func reconcileGitText(ctx context.Context, workDir string, args ...string) (string, error) {
	output, err := reconcileGitRaw(ctx, workDir, args...)
	return strings.TrimSpace(string(output)), err
}

func reconcileGitRaw(ctx context.Context, workDir string, args ...string) ([]byte, error) {
	return reconcileGitRawInput(ctx, workDir, nil, args...)
}

func reconcileGitRawInput(ctx context.Context, workDir string, input []byte, args ...string) ([]byte, error) {
	commandArgs := append([]string{"-c", "core.fsmonitor=false", "-c", "commit.gpgSign=false"}, args...)
	command := exec.CommandContext(ctx, "git", commandArgs...)
	command.Dir = workDir
	command.Env = append(commandDependenciesForContext(ctx).environ(), "GIT_TERMINAL_PROMPT=0")
	if input != nil {
		command.Stdin = strings.NewReader(string(input))
	}
	output, err := command.CombinedOutput()
	if err != nil {
		diagnostic := strings.TrimSpace(string(output))
		if diagnostic == "" {
			return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
		}
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, diagnostic)
	}
	return output, nil
}

func inspectReconcileRuns(
	ctx context.Context,
	repository string,
	opts reconcileOptions,
	runs reconcileRunSelection,
) reconcileReport {
	mode := "dry-run"
	if opts.apply {
		mode = "apply"
	} else if opts.discardSuperseded {
		mode = "discard-superseded"
	} else if opts.discardDirty != "" {
		mode = "discard-dirty"
	} else if opts.carryForward {
		mode = "carry-forward"
	}
	report := reconcileReport{
		SchemaVersion:       reconcileSchemaVersion,
		Mode:                mode,
		Repository:          repository,
		ApplyCommand:        reconcileApplyCommand(opts.runID),
		Results:             make([]reconcileResult, 0, len(runs.selected)),
		ProcessCandidates:   make([]reconcileDebrisResult, 0),
		RunBranchCandidates: make([]reconcileDebrisResult, 0),
		StagingCandidates:   make([]reconcileDebrisResult, 0),
		PreservedCandidates: make([]reconcileDebrisResult, 0),
	}
	classifications := make(map[string]string, len(runs.selected))
	for _, run := range runs.selected {
		inspected, err := runworktree.InspectTerminalRunMerged(ctx, run, runs.mergedHeads)
		result := newReconcileResult(inspected, opts.apply)
		if err != nil {
			result.Classification = string(runworktree.ReconciliationUnknown)
			result.RefusalReason = err.Error()
			result.Action = "inspect Git state and rerun: " + reconcileRetryCommand(run.ID)
			report.Summary.OperationalFailures++
		} else {
			disposition, dispositionErr := daemon.ClassifySupersededBranch(ctx, run, runs.coverage)
			applyReconcileBranchDisposition(&result, opts, disposition, dispositionErr)
		}
		report.Results = append(report.Results, result)
		classifications[run.ID] = result.Classification
		countReconcileClassification(&report.Summary, result.Classification)
	}
	// Keep the legacy results field unchanged while naming the same Run
	// collection explicitly for additive schema consumers. The slice is fully
	// populated before this alias is taken, and apply only updates its elements.
	report.Runs = report.Results
	report.Summary.Total = len(report.Results)
	inspectReconcileProcesses(ctx, opts, runs, &report)
	withholdDirtyDiscardFromLiveRuns(&report)
	report.DiscardDirtyDigest = dirtyDiscardDigest(report.Results)
	if report.DiscardDirtyDigest != "" {
		report.DiscardDirtyCommand = reconcileRetryCommand(opts.runID) + " --discard-dirty " + report.DiscardDirtyDigest
		if mode == "dry-run" {
			for index := range report.Results {
				result := &report.Results[index]
				if len(result.DiscardPaths) != 0 {
					result.Action = fmt.Sprintf("would discard %d uncommitted path(s) with --discard-dirty", len(result.DiscardPaths))
				}
			}
		}
	}
	inspectReconcileRunBranches(ctx, repository, opts, runs, classifications, &report)
	inspectReconcileStaging(ctx, repository, opts, &report)
	if opts.runID == "" {
		inspectReconcileItemBranches(ctx, repository, opts, runs, &report)
		inspectReconcileEmptyDirectories(runs.worktreeLocation, opts.apply, &report)
	}
	report.DebrisSummary.ProcessCandidates = len(report.ProcessCandidates)
	report.DebrisSummary.RunBranchCandidates = len(report.RunBranchCandidates)
	report.DebrisSummary.StagingCandidates = len(report.StagingCandidates)
	report.DebrisSummary.Preserved = len(report.PreservedCandidates)
	return report
}

const emptyRepositoryDirectoryProof = "repository directory under the Worktree Root holds nothing"

func emptyRepositoryDirectoryCandidate(path, action string) reconcileDebrisResult {
	return reconcileDebrisResult{
		Kind:     "emptyRepositoryDirectory",
		Worktree: path,
		Proof:    emptyRepositoryDirectoryProof,
		Action:   action,
	}
}

func recordEmptyRepositoryDirectoryFailure(location string, err error, report *reconcileReport) {
	candidate := emptyRepositoryDirectoryCandidate(location, "preserve")
	candidate.RefusalReason = err.Error()
	report.EmptyDirectoryCandidates = append(report.EmptyDirectoryCandidates, candidate)
	report.Summary.OperationalFailures++
}

func inspectReconcileEmptyDirectories(location string, apply bool, report *reconcileReport) {
	paths, err := runworktree.EmptyRepositoryDirectories(location)
	if err != nil {
		recordEmptyRepositoryDirectoryFailure(location, err, report)
		return
	}
	action := "would remove with --apply"
	if apply {
		action = "remove after the Run releases"
	}
	for _, path := range paths {
		report.EmptyDirectoryCandidates = append(report.EmptyDirectoryCandidates, emptyRepositoryDirectoryCandidate(path, action))
	}
}

func applyReconcileEmptyDirectories(location string, report *reconcileReport) {
	paths, err := runworktree.EmptyRepositoryDirectories(location)
	if err != nil {
		recordEmptyRepositoryDirectoryFailure(location, err, report)
		return
	}
	for _, path := range paths {
		index := slices.IndexFunc(report.EmptyDirectoryCandidates, func(candidate reconcileDebrisResult) bool {
			return candidate.Worktree == path
		})
		if index < 0 {
			report.EmptyDirectoryCandidates = append(report.EmptyDirectoryCandidates, emptyRepositoryDirectoryCandidate(path, "remove after the Run releases"))
			index = len(report.EmptyDirectoryCandidates) - 1
		}
		candidate := &report.EmptyDirectoryCandidates[index]
		if err := runworktree.RemoveEmptyRepositoryDirectory(location, path); err != nil {
			candidate.Action = "preserve"
			candidate.RefusalReason = err.Error()
			report.Summary.OperationalFailures++
			continue
		}
		candidate.Action = "removed"
		candidate.RefusalReason = ""
		report.DebrisSummary.EmptyDirectoriesRemoved++
	}
	slices.SortFunc(report.EmptyDirectoryCandidates, func(a, b reconcileDebrisResult) int {
		return strings.Compare(a.Worktree, b.Worktree)
	})
}

func inspectReconcileStaging(
	ctx context.Context,
	repository string,
	opts reconcileOptions,
	report *reconcileReport,
) {
	candidates, err := runworktree.InspectCarryForwardStaging(ctx, repository)
	if err != nil {
		report.Summary.OperationalFailures++
		return
	}
	for _, inspected := range candidates {
		candidate := reconcileDebrisResult{
			Kind:          "staging",
			OwnerPID:      inspected.OwnerPID,
			Worktree:      inspected.Worktree,
			Proof:         inspected.Proof,
			RefusalReason: inspected.RefusalReason,
			staging:       inspected,
		}
		if inspected.Stale {
			candidate.Action = debrisCandidateAction(opts.apply || opts.carryForward)
		} else {
			candidate.Action = "preserve"
			report.PreservedCandidates = append(report.PreservedCandidates, candidate)
		}
		report.StagingCandidates = append(report.StagingCandidates, candidate)
	}
}

func applyReconcileBranchDisposition(
	result *reconcileResult,
	opts reconcileOptions,
	disposition daemon.BranchDisposition,
	dispositionErr error,
) {
	if result == nil {
		return
	}
	result.disposition = disposition
	if !opts.discardSuperseded && reconcileResultUsesMergedHeadProof(*result) {
		return
	}
	if dispositionErr != nil {
		if opts.discardSuperseded {
			result.Action = "preserve"
			result.RefusalReason = dispositionErr.Error()
		}
		return
	}
	if !disposition.Superseded {
		if opts.discardSuperseded && strings.TrimSpace(disposition.RefusalReason) != "" {
			result.Action = "preserve"
			result.RefusalReason = disposition.RefusalReason
		}
		return
	}
	// Keep legacy --apply classification and cleanup unchanged. The named
	// disposition reports only branches that actually held Run commits.
	if opts.apply || (!opts.discardSuperseded && len(disposition.Commits) == 0) {
		return
	}
	result.Classification = string(runworktree.ReconciliationSuperseded)
	result.Evidence = disposition.Reason
	result.RefusalReason = ""
	if opts.discardSuperseded {
		result.Action = "discard after writing branch record"
	} else {
		result.Action = "would discard with --discard-superseded"
	}
}

func reconcileResultUsesMergedHeadProof(result reconcileResult) bool {
	if !reconcileClassificationReleasable(result.Classification) {
		return false
	}
	return strings.Contains(result.Evidence, "merged head") ||
		strings.Contains(result.Evidence, "default branch ")
}

func inspectReconcileProcesses(
	ctx context.Context,
	opts reconcileOptions,
	runs reconcileRunSelection,
	report *reconcileReport,
) {
	selected := reconcileRunIDs(runs.selected)
	controller := commandDependenciesForContext(ctx).reconcileProcesses
	for _, run := range runs.all {
		if run.OwnerPID == nil || *run.OwnerPID <= 0 {
			continue
		}
		pid := *run.OwnerPID
		if !store.IsTerminalState(run.State) {
			if opts.runID == "" {
				report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{
					Kind:          "process",
					RunID:         run.ID,
					Outcome:       run.State,
					OwnerPID:      pid,
					Action:        "preserve",
					RefusalReason: fmt.Sprintf("process tree belongs to Active Run %q", run.ID),
				})
			}
			continue
		}
		if !selected[run.ID] {
			continue
		}
		if run.OwnerIdentityUnproven {
			report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{
				Kind:          "process",
				RunID:         run.ID,
				Outcome:       run.State,
				OwnerPID:      pid,
				Action:        "preserve",
				RefusalReason: "recorded owner process identity is unproven",
			})
			continue
		}
		processIDs, err := controller.InspectTree(ctx, pid, run.OwnerIdentity)
		if errors.Is(err, store.ErrOwnerProcessIdentityMismatch) {
			action := "would release the Run owner record with --apply"
			if opts.apply {
				action = "release the Run owner record without a signal"
			}
			report.ProcessCandidates = append(report.ProcessCandidates, reconcileDebrisResult{
				Kind: "runOwnerRecord", RunID: run.ID, Outcome: run.State, OwnerPID: pid,
				ProcessIDs: []int{},
				Proof:      fmt.Sprintf("terminal Run %q outcome %q records owner PID %d, which now has a different start identity: the recorded owner ended", run.ID, run.State, pid),
				Action:     action, run: run,
			})
			continue
		}
		if err != nil {
			report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{
				Kind:          "process",
				RunID:         run.ID,
				Outcome:       run.State,
				OwnerPID:      pid,
				Action:        "preserve",
				RefusalReason: fmt.Sprintf("owned process tree cannot be proven: %v", err),
			})
			continue
		}
		if len(processIDs) == 0 {
			continue
		}
		report.ProcessCandidates = append(report.ProcessCandidates, reconcileDebrisResult{
			Kind:       "process",
			RunID:      run.ID,
			Outcome:    run.State,
			OwnerPID:   pid,
			ProcessIDs: append([]int(nil), processIDs...),
			Proof: fmt.Sprintf(
				"terminal Run %q outcome %q owns inspected live process tree %v",
				run.ID,
				run.State,
				processIDs,
			),
			Action: debrisCandidateAction(opts.apply),
			run:    run,
		})
	}
}

type reconcileBranchGroupKey struct {
	targetBranch string
	specSlug     string
}

func inspectReconcileRunBranches(
	ctx context.Context,
	repository string,
	opts reconcileOptions,
	runs reconcileRunSelection,
	existingClassifications map[string]string,
	report *reconcileReport,
) {
	selected := reconcileRunIDs(runs.selected)
	groups := make(map[reconcileBranchGroupKey][]store.Run)
	groupOrder := make([]reconcileBranchGroupKey, 0)
	for _, run := range runs.all {
		key := reconcileBranchGroupKey{
			targetBranch: strings.TrimSpace(run.LocalBranch),
			specSlug:     strings.TrimSpace(run.SpecSlug),
		}
		if key.targetBranch == "" || key.specSlug == "" {
			continue
		}
		if _, found := groups[key]; !found {
			groupOrder = append(groupOrder, key)
		}
		groups[key] = append(groups[key], run)
	}

	for _, key := range groupOrder {
		groupRuns := groups[key]
		classification, err := commandDependenciesForContext(ctx).classifyRunBranchSet(
			ctx,
			repository,
			key.targetBranch,
			key.specSlug,
			groupRuns,
		)
		if err != nil {
			for _, run := range groupRuns {
				if !selected[run.ID] {
					continue
				}
				report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{
					Kind:          "runBranch",
					RunID:         run.ID,
					Outcome:       run.State,
					RunBranch:     runworktree.BranchName(run.ID),
					TargetBranch:  key.targetBranch,
					Worktree:      run.WorkDir,
					SpecSlug:      key.specSlug,
					Action:        "preserve",
					RefusalReason: fmt.Sprintf("Run Branch set cannot be proven: %v", err),
				})
			}
			continue
		}

		for _, run := range groupRuns {
			active := !store.IsTerminalState(run.State)
			if !selected[run.ID] && !(opts.runID == "" && active) {
				continue
			}
			branch := runworktree.BranchName(run.ID)
			if active {
				if branch == classification.Current || slices.Contains(classification.Preserved, branch) {
					report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{
						Kind:          "runBranch",
						RunID:         run.ID,
						Outcome:       run.State,
						RunBranch:     branch,
						TargetBranch:  key.targetBranch,
						Worktree:      run.WorkDir,
						SpecSlug:      key.specSlug,
						Action:        "preserve",
						RefusalReason: fmt.Sprintf("Run Branch belongs to Active Run %q", run.ID),
					})
				}
				continue
			}
			if reconcileClassificationReleasable(existingClassifications[run.ID]) ||
				existingClassifications[run.ID] == string(runworktree.ReconciliationReleased) {
				continue
			}
			if slices.Contains(classification.Releasable, branch) {
				if existingClassifications[run.ID] != string(runworktree.ReconciliationUnintegrated) {
					report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{
						Kind:          "runBranch",
						RunID:         run.ID,
						Outcome:       run.State,
						RunBranch:     branch,
						TargetBranch:  key.targetBranch,
						Worktree:      run.WorkDir,
						SpecSlug:      key.specSlug,
						Action:        "preserve",
						RefusalReason: fmt.Sprintf("Run Worktree classification %q is not a clean releasable branch surface", existingClassifications[run.ID]),
					})
					continue
				}
				proof := classification.ReleasableProofs[branch]
				if proof == "" {
					report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{
						Kind:          "runBranch",
						RunID:         run.ID,
						Outcome:       run.State,
						RunBranch:     branch,
						TargetBranch:  key.targetBranch,
						Worktree:      run.WorkDir,
						SpecSlug:      key.specSlug,
						Action:        "preserve",
						RefusalReason: "Run Branch superseding proof is missing",
					})
					continue
				}
				report.RunBranchCandidates = append(report.RunBranchCandidates, reconcileDebrisResult{
					Kind:              "runBranch",
					RunID:             run.ID,
					Outcome:           run.State,
					RunBranch:         branch,
					TargetBranch:      key.targetBranch,
					Worktree:          run.WorkDir,
					SpecSlug:          key.specSlug,
					SupersedingReport: proof,
					Proof: fmt.Sprintf(
						"Run Branch %q is superseded by QA Report %q; registered Run Worktree %q was inspected clean",
						branch,
						proof,
						run.WorkDir,
					),
					Action:         debrisCandidateAction(opts.apply),
					run:            run,
					classification: classification,
				})
				continue
			}
			if reason := classification.PreservedReasons[branch]; reason != "" {
				report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{
					Kind:          "runBranch",
					RunID:         run.ID,
					Outcome:       run.State,
					RunBranch:     branch,
					TargetBranch:  key.targetBranch,
					Worktree:      run.WorkDir,
					SpecSlug:      key.specSlug,
					Action:        "preserve",
					RefusalReason: reason,
				})
			} else if branch == classification.Current {
				report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{
					Kind:              "runBranch",
					RunID:             run.ID,
					Outcome:           run.State,
					RunBranch:         branch,
					TargetBranch:      key.targetBranch,
					Worktree:          run.WorkDir,
					SpecSlug:          key.specSlug,
					SupersedingReport: classification.CurrentReport,
					Action:            "preserve",
					RefusalReason:     "Run Branch carries current QA Report evidence and is not superseded",
				})
			}
		}
	}
}

func reconcileRunIDs(runs []store.Run) map[string]bool {
	ids := make(map[string]bool, len(runs))
	for _, run := range runs {
		ids[run.ID] = true
	}
	return ids
}

func debrisCandidateAction(apply bool) string {
	if apply {
		return "reclaim after fresh proof"
	}
	return "would reclaim with --apply"
}

func newReconcileResult(
	inspected runworktree.RunWorktreeReconciliation,
	apply bool,
) reconcileResult {
	result := reconcileResult{
		RunID:             inspected.RunID,
		Outcome:           inspected.Outcome,
		Classification:    string(inspected.State),
		RunBranch:         inspected.Branch,
		RunHead:           inspected.RunHead,
		TargetBranch:      inspected.TargetBranch,
		TargetHead:        inspected.TargetHead,
		Worktree:          inspected.Path,
		SupersedingReport: inspected.SupersedingReport,
		Evidence:          inspected.Reason,
		DiscardPaths:      slices.Clone(inspected.DiscardPaths),
		inspected:         inspected,
	}
	switch inspected.State {
	case runworktree.ReconciliationSafe, runworktree.ReconciliationSuperseded:
		if apply {
			result.Action = "release after fresh safety proof"
		} else {
			result.Action = "would release with --apply"
		}
	case runworktree.ReconciliationReleased:
		result.Action = "none"
	default:
		result.Action = "preserve"
		result.RefusalReason = inspected.Reason
	}
	return result
}

func discardSupersededReconcileResults(
	ctx context.Context,
	artifactRoot string,
	report *reconcileReport,
) int {
	if report == nil {
		return 0
	}
	refusals := 0
	for index := range report.Results {
		result := &report.Results[index]
		disposition := result.disposition
		if !disposition.Superseded {
			result.Action = "preserve"
			if strings.TrimSpace(result.RefusalReason) == "" {
				result.RefusalReason = disposition.RefusalReason
			}
			refusals++
			continue
		}
		recordPath := filepath.Join(artifactRoot, "runs", result.RunID, "branch-disposition.json")
		if err := daemon.RecordAndDiscardSupersededBranch(ctx, recordPath, disposition, time.Now().UTC()); err != nil {
			result.Action = "preserve"
			if _, statErr := os.Stat(recordPath); statErr == nil {
				result.Action += "; branch record written at " + recordPath
			}
			result.RefusalReason = err.Error()
			report.Summary.OperationalFailures++
			continue
		}
		result.Action = "discarded"
		result.RefusalReason = ""
		result.Evidence = disposition.Reason + "; branch record: " + recordPath
		report.Summary.Applied++
	}
	return refusals
}

func applyReconcileReport(
	ctx context.Context,
	homeDir string,
	opts reconcileOptions,
	report *reconcileReport,
) {
	applyReconcileProcesses(ctx, homeDir, report)
	applyReconcileWorktrees(ctx, homeDir, opts, report)
	applyReconcileStaging(ctx, report.Repository, report)
	applyReconcileItemBranches(ctx, homeDir, report)
	for index := range report.RunBranchCandidates {
		candidate := &report.RunBranchCandidates[index]
		if err := runworktree.ApplyRunBranchCandidate(ctx, candidate.classification, candidate.RunBranch); err != nil {
			candidate.Action = "preserve"
			candidate.RefusalReason = err.Error()
			report.DebrisSummary.Preserved++
			report.Summary.OperationalFailures++
			continue
		}
		candidate.Action = "released"
		candidate.RefusalReason = ""
		report.DebrisSummary.RunBranchesApplied++
	}

}

func applyReconcileStaging(ctx context.Context, repository string, report *reconcileReport) {
	for index := range report.StagingCandidates {
		candidate := &report.StagingCandidates[index]
		if !candidate.staging.Stale {
			continue
		}
		if err := runworktree.ReleaseCarryForwardStaging(ctx, repository, candidate.staging); err != nil {
			candidate.Action = "preserve"
			candidate.RefusalReason = err.Error()
			report.PreservedCandidates = append(report.PreservedCandidates, *candidate)
			report.DebrisSummary.Preserved++
			report.Summary.OperationalFailures++
			continue
		}
		candidate.Action = "released"
		candidate.RefusalReason = ""
		report.DebrisSummary.StagingApplied++
	}
}

func applyReconcileProcesses(ctx context.Context, homeDir string, report *reconcileReport) {
	var runStore *store.Store
	var openErr error
	for _, candidate := range report.ProcessCandidates {
		if candidate.Kind == "runOwnerRecord" {
			runStore, openErr = store.Open(ctx, homeDir)
			if openErr == nil {
				defer func() { _ = runStore.Close() }()
			}
			break
		}
	}

	controller := commandDependenciesForContext(ctx).reconcileProcesses
	for index := range report.ProcessCandidates {
		candidate := &report.ProcessCandidates[index]
		// A proven mismatch names a database record, never a process tree.
		if candidate.Kind == "runOwnerRecord" {
			released := false
			err := openErr
			if err == nil {
				released, err = runStore.ReleaseStaleRunOwnerRecord(ctx, candidate.RunID, candidate.OwnerPID, candidate.run.OwnerIdentity,
					fmt.Sprintf("reconcile proved owner PID %d now has a different start identity", candidate.OwnerPID))
			}
			switch {
			case err != nil:
				candidate.Action = "preserve"
				candidate.RefusalReason = fmt.Sprintf("release Run owner record: %v", err)
				report.DebrisSummary.Preserved++
				report.Summary.OperationalFailures++
			case released:
				candidate.Action = "released Run owner record; no signal sent"
				report.DebrisSummary.RunOwnerRecordsReleased++
			default:
				candidate.Action = "none; Run owner record already released"
			}
			continue
		}
		outcomes, err := controller.TerminateTreeAndWait(
			ctx,
			candidate.OwnerPID,
			candidate.run.OwnerIdentity,
		)
		if err == nil {
			for _, outcome := range outcomes {
				if outcome.Proven {
					continue
				}
				err = fmt.Errorf("process %d absence was not proven: %s", outcome.PID, outcome.Reason)
				break
			}
		}
		if err != nil {
			candidate.Action = "preserve"
			candidate.RefusalReason = err.Error()
			report.DebrisSummary.Preserved++
			report.Summary.OperationalFailures++
			continue
		}
		if len(outcomes) == 0 {
			candidate.Action = "none; process tree already absent"
			continue
		}
		candidate.Action = "terminated"
		candidate.RefusalReason = ""
		report.DebrisSummary.ProcessesApplied++
	}
}

func applyReconcileWorktrees(
	ctx context.Context,
	homeDir string,
	opts reconcileOptions,
	report *reconcileReport,
) {
	hasCandidates := false
	for _, result := range report.Results {
		if reconcileClassificationReleasable(result.Classification) {
			hasCandidates = true
			break
		}
	}
	if !hasCandidates {
		return
	}
	runStore, err := store.Open(ctx, homeDir)
	if err != nil {
		for index := range report.Results {
			if !reconcileClassificationReleasable(report.Results[index].Classification) {
				continue
			}
			report.Results[index].Action = "preserved; repair the Run Database and rerun: " +
				reconcileApplyCommand(opts.runID)
			report.Results[index].RefusalReason = fmt.Sprintf("open Run Database for apply: %v", err)
			report.Summary.OperationalFailures++
		}
		return
	}
	defer func() {
		_ = runStore.Close()
	}()

	for index := range report.Results {
		result := &report.Results[index]
		if !reconcileClassificationReleasable(result.Classification) {
			continue
		}
		if err := runworktree.ApplyTerminalRun(ctx, runStore, result.inspected); err != nil {
			result.Action = "preserved; inspect remaining Git state and rerun: " +
				reconcileApplyCommand(result.RunID)
			result.RefusalReason = err.Error()
			report.Summary.OperationalFailures++
			continue
		}
		result.Action = "released"
		result.RefusalReason = ""
		report.Summary.Applied++
	}
}

func reconcileClassificationReleasable(classification string) bool {
	switch runworktree.ReconciliationState(classification) {
	case runworktree.ReconciliationSafe, runworktree.ReconciliationSuperseded:
		return true
	default:
		return false
	}
}

func countReconcileClassification(summary *reconcileSummary, classification string) {
	switch runworktree.ReconciliationState(classification) {
	case runworktree.ReconciliationSafe:
		summary.Safe++
	case runworktree.ReconciliationSuperseded:
		summary.Superseded++
	case runworktree.ReconciliationUnintegrated:
		summary.Unintegrated++
		summary.Preserved++
	case runworktree.ReconciliationDirty:
		summary.Dirty++
		summary.Preserved++
	case runworktree.ReconciliationUnknown:
		summary.Unknown++
		summary.Preserved++
	case runworktree.ReconciliationReleased:
		summary.Released++
	}
}

func printReconcileReport(stdout io.Writer, format string, report reconcileReport) error {
	if format == "json" {
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		return encoder.Encode(report)
	}
	_, err := io.WriteString(stdout, reconcileText(report))
	return err
}

func reconcileText(report reconcileReport) string {
	var output strings.Builder
	fmt.Fprintf(&output, "Repository: %s\n", report.Repository)
	fmt.Fprintf(&output, "Mode: %s\n", report.Mode)
	for _, result := range report.Results {
		fmt.Fprintf(&output, "Run: %s\n", textReconcileValue(result.RunID))
		fmt.Fprintf(&output, "  outcome: %s\n", textReconcileValue(result.Outcome))
		fmt.Fprintf(&output, "  classification: %s\n", textReconcileValue(result.Classification))
		fmt.Fprintf(&output, "  run-branch: %s\n", textReconcileValue(result.RunBranch))
		fmt.Fprintf(&output, "  run-head: %s\n", textReconcileValue(result.RunHead))
		fmt.Fprintf(&output, "  target-branch: %s\n", textReconcileValue(result.TargetBranch))
		fmt.Fprintf(&output, "  target-head: %s\n", textReconcileValue(result.TargetHead))
		fmt.Fprintf(&output, "  worktree: %s\n", textReconcileValue(result.Worktree))
		fmt.Fprintf(&output, "  superseding-report: %s\n", textReconcileValue(result.SupersedingReport))
		fmt.Fprintf(&output, "  evidence: %s\n", textReconcileValue(result.Evidence))
		fmt.Fprintf(&output, "  action: %s\n", textReconcileValue(result.Action))
		fmt.Fprintf(&output, "  refusal-reason: %s\n", textReconcileValue(result.RefusalReason))
		for _, path := range result.DiscardPaths {
			fmt.Fprintf(&output, "  discard-path: %s\n", path)
		}
	}
	for _, candidate := range report.ProcessCandidates {
		heading := "Process candidate"
		if candidate.Kind == "runOwnerRecord" {
			heading = "Run owner record candidate"
		}
		fmt.Fprintf(&output, "%s: Run %s owner PID %d\n", heading, candidate.RunID, candidate.OwnerPID)
		fmt.Fprintf(&output, "  process-ids: %v\n", candidate.ProcessIDs)
		fmt.Fprintf(&output, "  proof: %s\n", textReconcileValue(candidate.Proof))
		fmt.Fprintf(&output, "  action: %s\n", textReconcileValue(candidate.Action))
		fmt.Fprintf(&output, "  refusal-reason: %s\n", textReconcileValue(candidate.RefusalReason))
	}
	for _, candidate := range report.RunBranchCandidates {
		fmt.Fprintf(&output, "Run Branch candidate: %s (Run %s)\n", candidate.RunBranch, candidate.RunID)
		fmt.Fprintf(&output, "  target-branch: %s\n", textReconcileValue(candidate.TargetBranch))
		fmt.Fprintf(&output, "  worktree: %s\n", textReconcileValue(candidate.Worktree))
		fmt.Fprintf(&output, "  superseding-report: %s\n", textReconcileValue(candidate.SupersedingReport))
		fmt.Fprintf(&output, "  proof: %s\n", textReconcileValue(candidate.Proof))
		fmt.Fprintf(&output, "  action: %s\n", textReconcileValue(candidate.Action))
		fmt.Fprintf(&output, "  refusal-reason: %s\n", textReconcileValue(candidate.RefusalReason))
	}
	if report.ItemBranchCandidates != nil {
		for _, candidate := range *report.ItemBranchCandidates {
			fmt.Fprintf(&output, "Item branch candidate: %s (Spec %s)\n", candidate.ItemBranch, candidate.SpecSlug)
			fmt.Fprintf(&output, "  head: %s\n", textReconcileValue(candidate.Head))
			fmt.Fprintf(&output, "  worktree: %s\n", textReconcileValue(candidate.Worktree))
			fmt.Fprintf(&output, "  proof: %s\n", textReconcileValue(candidate.Proof))
			fmt.Fprintf(&output, "  action: %s\n", textReconcileValue(candidate.Action))
			fmt.Fprintf(&output, "  refusal-reason: %s\n", textReconcileValue(candidate.RefusalReason))
		}
	}
	for _, candidate := range report.StagingCandidates {
		fmt.Fprintf(&output, "Staging candidate: %s\n", textReconcileValue(candidate.Worktree))
		fmt.Fprintf(&output, "  owner-pid: %d\n", candidate.OwnerPID)
		fmt.Fprintf(&output, "  proof: %s\n", textReconcileValue(candidate.Proof))
		fmt.Fprintf(&output, "  action: %s\n", textReconcileValue(candidate.Action))
		fmt.Fprintf(&output, "  refusal-reason: %s\n", textReconcileValue(candidate.RefusalReason))
	}
	for _, candidate := range report.PreservedCandidates {
		fmt.Fprintf(&output, "Preserved candidate: kind=%s Run=%s\n", candidate.Kind, candidate.RunID)
		if candidate.Kind == "itemBranch" {
			fmt.Fprintf(&output, "  item-branch: %s\n", textReconcileValue(candidate.ItemBranch))
			fmt.Fprintf(&output, "  head: %s\n", textReconcileValue(candidate.Head))
		} else {
			fmt.Fprintf(&output, "  owner-pid: %d\n", candidate.OwnerPID)
			fmt.Fprintf(&output, "  run-branch: %s\n", textReconcileValue(candidate.RunBranch))
		}
		fmt.Fprintf(&output, "  worktree: %s\n", textReconcileValue(candidate.Worktree))
		fmt.Fprintf(&output, "  action: %s\n", textReconcileValue(candidate.Action))
		fmt.Fprintf(&output, "  refusal-reason: %s\n", textReconcileValue(candidate.RefusalReason))
	}
	for _, candidate := range report.CarryForwards {
		fmt.Fprintf(&output, "Carry-forward candidate: Task %s (Run %s)\n", candidate.TaskID, candidate.RunID)
		fmt.Fprintf(&output, "  commit: %s\n", textReconcileValue(candidate.Commit))
		fmt.Fprintf(&output, "  task-file: %s\n", textReconcileValue(candidate.TaskFile))
		fmt.Fprintf(&output, "  inputs-moved: %t\n", candidate.InputsMoved)
		fmt.Fprintf(&output, "  moved-inputs: %v\n", candidate.MovedInputs)
		fmt.Fprintf(&output, "  amended-inputs: %v\n", candidate.AmendedInputs)
		fmt.Fprintf(&output, "  action: %s\n", textReconcileValue(candidate.Action))
		fmt.Fprintf(&output, "  refusal-reason: %s\n", textReconcileValue(candidate.RefusalReason))
	}
	for _, candidate := range report.EmptyDirectoryCandidates {
		fmt.Fprintf(&output, "Empty repository directory: %s\n", candidate.Worktree)
		fmt.Fprintf(&output, "  action: %s\n", candidate.Action)
		if candidate.RefusalReason != "" {
			fmt.Fprintf(&output, "  refusal-reason: %s\n", candidate.RefusalReason)
		}
	}
	summary := report.Summary
	fmt.Fprintf(
		&output,
		"Summary: total=%d safe=%d superseded=%d unintegrated=%d dirty=%d unknown=%d released=%d applied=%d preserved=%d operational-failures=%d\n",
		summary.Total,
		summary.Safe,
		summary.Superseded,
		summary.Unintegrated,
		summary.Dirty,
		summary.Unknown,
		summary.Released,
		summary.Applied,
		summary.Preserved,
		summary.OperationalFailures,
	)
	fmt.Fprintf(
		&output,
		"Debris summary: process-candidates=%d run-branch-candidates=%d staging-candidates=%d staging-applied=%d preserved=%d processes-applied=%d run-owner-records-released=%d run-branches-applied=%d item-branch-candidates=%d item-branches-applied=%d\n",
		report.DebrisSummary.ProcessCandidates,
		report.DebrisSummary.RunBranchCandidates,
		report.DebrisSummary.StagingCandidates,
		report.DebrisSummary.StagingApplied,
		report.DebrisSummary.Preserved,
		report.DebrisSummary.ProcessesApplied,
		report.DebrisSummary.RunOwnerRecordsReleased,
		report.DebrisSummary.RunBranchesApplied,
		report.DebrisSummary.ItemBranchCandidates,
		report.DebrisSummary.ItemBranchesApplied,
	)
	if report.Mode == "dry-run" {
		fmt.Fprintf(&output, "Apply with: %s\n", report.ApplyCommand)
		if report.DiscardDirtyCommand != "" {
			fmt.Fprintf(&output, "Discard dirty leftovers with: %s\n", report.DiscardDirtyCommand)
		}
	}
	return output.String()
}

func textReconcileValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func reconcileApplyCommand(runID string) string {
	if strings.TrimSpace(runID) == "" {
		return "roundfix reconcile --apply"
	}
	return "roundfix reconcile " + strings.TrimSpace(runID) + " --apply"
}

func reconcileRetryCommand(runID string) string {
	if strings.TrimSpace(runID) == "" {
		return "roundfix reconcile"
	}
	return "roundfix reconcile " + strings.TrimSpace(runID)
}

func sameRepository(run store.Run, repository string) bool {
	repositoryKey, err := roundconfig.RepositoryRoot(repository)
	if err != nil {
		return false
	}
	candidate := strings.TrimSpace(run.RepositoryRoot)
	if candidate == "" {
		candidate, err = roundconfig.RepositoryRoot(run.GitRoot)
		if err != nil {
			return false
		}
	}
	if resolved, err := filepath.EvalSymlinks(candidate); err == nil {
		candidate = resolved
	}
	return filepath.Clean(candidate) == filepath.Clean(repositoryKey)
}

func printReconcileValidationFailure(err error, stderr io.Writer) {
	fmt.Fprintf(stderr, "%s: reconcile failed: %v\n", app.Name, err)
	fmt.Fprintf(stderr, "Run '%s reconcile --help' for usage.\n", app.Name)
}

func printReconcileOperationalFailure(err error, nextAction string, stderr io.Writer) {
	fmt.Fprintf(stderr, "%s: reconcile failed: %v\n", app.Name, err)
	fmt.Fprintf(stderr, "Next safe action: %s\n", nextAction)
}

// Read live items through the reconciliation reader, including repository aliases
// accepted by the Delivery Queue merge-record loader.
func loadLiveItemBranches(ctx context.Context, reader *store.Store, repository string) ([]string, error) {
	resolved, err := filepath.EvalSymlinks(repository)
	if err != nil {
		return nil, fmt.Errorf("resolve repository for live Delivery Queue items: %w", err)
	}
	roots := []string{resolved}
	if filepath.Clean(repository) != filepath.Clean(resolved) {
		roots = append(roots, repository)
	}
	live := make([]string, 0)
	for _, root := range roots {
		queue, found, err := reader.DeliveryQueue(ctx, root)
		if err != nil {
			return nil, fmt.Errorf("read live Delivery Queue items: %w", err)
		}
		if !found {
			continue
		}
		for _, item := range queue.Items {
			if item.Stage != store.DeliveryStageMerged && strings.TrimSpace(item.Branch) != "" {
				live = append(live, strings.TrimSpace(item.Branch))
			}
		}
	}
	return live, nil
}

func inspectReconcileItemBranches(ctx context.Context, repository string, opts reconcileOptions, runs reconcileRunSelection, report *reconcileReport) {
	candidates := make([]reconcileDebrisResult, 0)
	report.ItemBranchCandidates = &candidates
	inspected, err := runworktree.InspectItemBranches(ctx, repository, runs.worktreeLocation, runs.liveItemBranches)
	if err != nil {
		report.Summary.OperationalFailures++
		report.PreservedCandidates = append(report.PreservedCandidates, reconcileDebrisResult{Kind: "itemBranch", Action: "preserve", RefusalReason: err.Error()})
		return
	}
	for _, item := range inspected {
		candidate := reconcileDebrisResult{Kind: "itemBranch", SpecSlug: item.SpecSlug, ItemBranch: item.Branch, Head: item.Head, Worktree: item.Worktree, Proof: item.Proof, RefusalReason: item.RefusalReason, itemBranch: item}
		if item.Releasable {
			candidate.Action = debrisCandidateAction(opts.apply)
			candidates = append(candidates, candidate)
		} else {
			candidate.Action = "preserve"
			report.PreservedCandidates = append(report.PreservedCandidates, candidate)
		}
	}
	report.DebrisSummary.ItemBranchCandidates = len(candidates)
}

func applyReconcileItemBranches(ctx context.Context, homeDir string, report *reconcileReport) {
	if report.ItemBranchCandidates == nil {
		return
	}
	for index := range *report.ItemBranchCandidates {
		candidate := &(*report.ItemBranchCandidates)[index]
		err := applyReconcileItemBranch(ctx, homeDir, report.Repository, candidate.itemBranch)
		if err != nil {
			candidate.Action = "preserve"
			candidate.RefusalReason = err.Error()
			report.PreservedCandidates = append(report.PreservedCandidates, *candidate)
			report.DebrisSummary.Preserved++
			report.Summary.OperationalFailures++
			continue
		}
		candidate.Action = "released"
		candidate.RefusalReason = ""
		report.DebrisSummary.ItemBranchesApplied++
	}
}

func applyReconcileItemBranch(ctx context.Context, homeDir, repository string, item runworktree.ItemBranchReconciliation) error {
	reader, err := store.OpenReader(ctx, homeDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("reinspect live Delivery Queue items: %w", err)
	}
	if err == nil {
		defer func() { _ = reader.Close() }()
		live, err := loadLiveItemBranches(ctx, reader, repository)
		if err != nil {
			return err
		}
		if slices.Contains(live, item.Branch) {
			return fmt.Errorf("item branch belongs to live Delivery Queue item %q", item.SpecSlug)
		}
	}
	return runworktree.ApplyItemBranch(ctx, item)
}

func validDirtyDiscardDigest(digest string) bool {
	if len(digest) != sha256.Size*2 {
		return false
	}
	for _, char := range digest {
		if !(char >= '0' && char <= '9') && !(char >= 'a' && char <= 'f') {
			return false
		}
	}
	return true
}

func withholdDirtyDiscardFromLiveRuns(report *reconcileReport) {
	live := make(map[string]bool)
	for _, candidates := range [][]reconcileDebrisResult{report.ProcessCandidates, report.PreservedCandidates} {
		for _, candidate := range candidates {
			if candidate.Kind == "process" {
				live[candidate.RunID] = true
			}
		}
	}
	for index := range report.Results {
		result := &report.Results[index]
		if live[result.RunID] && len(result.DiscardPaths) != 0 {
			result.DiscardPaths = nil
			result.RefusalReason = "a live process tree is attributed to this Run, so its dirty leftovers are not offered for discard"
		}
	}
}

func dirtyDiscardDigest(results []reconcileResult) string {
	candidates := make([]reconcileResult, 0)
	for _, result := range results {
		if len(result.DiscardPaths) != 0 {
			candidates = append(candidates, result)
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	slices.SortFunc(candidates, func(a, b reconcileResult) int { return strings.Compare(a.RunID, b.RunID) })
	digest := sha256.New()
	for _, result := range candidates {
		paths := slices.Clone(result.DiscardPaths)
		slices.Sort(paths)
		for _, value := range append([]string{result.RunID, result.RunHead, result.Worktree}, paths...) {
			_, _ = digest.Write([]byte(value))
			_, _ = digest.Write([]byte{0})
		}
		_, _ = digest.Write([]byte{0})
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func discardDirtyReconcileResults(ctx context.Context, artifactRoot string, report *reconcileReport) {
	for index := range report.Results {
		result := &report.Results[index]
		if len(result.DiscardPaths) == 0 {
			continue
		}
		recordPath := filepath.Join(artifactRoot, "runs", result.RunID, "branch-disposition.json")
		disposition := daemon.BranchDisposition{
			RunID: result.RunID, Branch: result.RunBranch, TargetBranch: result.TargetBranch,
			RunHead: result.RunHead, TargetHead: result.TargetHead, Worktree: result.Worktree,
			Commits: []string{}, ChangedFiles: []string{},
			Reason:        "dirty leftovers discarded by a confirmed Dirty Discard",
			RefusalReason: result.Evidence, DiscardedPaths: slices.Clone(result.DiscardPaths),
			DiscardDigest: report.DiscardDirtyDigest,
		}
		err := daemon.WriteDirtyDiscardRecord(recordPath, disposition, time.Now().UTC())
		if err == nil {
			err = runworktree.DiscardDirtyTerminalRun(ctx, result.inspected)
		}
		if err != nil {
			result.Action = "preserve"
			result.RefusalReason = err.Error()
			report.Summary.OperationalFailures++
			continue
		}
		result.Action = "discarded"
		result.Evidence += "; branch record: " + recordPath
		result.RefusalReason = ""
		report.Summary.Applied++
	}
}
