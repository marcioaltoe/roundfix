package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	roundconfig "roundfix/internal/config"
	"roundfix/internal/delivery"
	"roundfix/internal/preflight"
	"roundfix/internal/spec"
	"roundfix/internal/store"
)

const deliverUsage = `Usage:
  roundfix deliver plan [--json] [<slug>...]
  roundfix deliver start <slug>...
  roundfix deliver status
  roundfix deliver wait [--json]
  roundfix deliver resume
  roundfix deliver retry <slug>
  roundfix deliver stop

Records and advances an ordered queue of Specs. The detached owner survives the
calling terminal. A blocked item is parked and the owner continues with the
next item.

Commands:
  plan    Report which Specs are approved to run
  start   Validate and record a new queue, then start its detached owner
  status  Print every queued Spec's stage, blocker and item worktree
  wait    Wait silently for a decision or queue outcome
  resume  Start a detached owner for the persisted queue
  retry   Return one parked Spec to the queue and reach its owner
  stop    Prove and terminate the persisted queue owner

Flags:
  --max-duration <duration>  Set a positive queue duration
  --max-retries <n>          Set the per-item retry limit to at least 1
  --max-tokens <n>           Set the queue token ceiling to at least 1
`

var deliverStartValueFlags = map[string]bool{
	"max-duration": true,
	"max-retries":  true,
	"max-tokens":   true,
}

type deliverStartOptions struct {
	Slugs       []string
	MaxDuration time.Duration
	MaxRetries  int
	MaxTokens   int64
}

type deliveryEngine interface {
	Run(context.Context, string) (delivery.EngineResult, error)
	Retry(context.Context, string, string) (delivery.RetryResult, error)
}

func runDeliverCommand(
	ctx context.Context,
	args []string,
	stdout, stderr io.Writer,
	detachChild *detachChild,
	environment commandEnvironment,
) int {
	if commandWantsHelp(args) || len(args) == 0 {
		fmt.Fprint(stdout, deliverUsage)
		return exitOK
	}

	subcommand := args[0]
	subcommandArgs := args[1:]
	switch subcommand {
	case "plan":
		return runDeliverPlan(ctx, subcommandArgs, stdout, stderr, environment)
	case "start":
		return runDeliverStart(ctx, subcommandArgs, stdout, stderr, environment)
	case "wait":
		return runDeliverWait(ctx, subcommandArgs, stdout, stderr, environment)
	case "status":
		return runDeliverStatus(ctx, subcommandArgs, stdout, stderr, environment)
	case "resume":
		if detachChild != nil {
			return runDeliveryOwner(ctx, subcommandArgs, stdout, stderr, detachChild, environment)
		}
		return runDeliverResume(ctx, subcommandArgs, stdout, stderr, environment)
	case "retry":
		return runDeliverRetry(ctx, subcommandArgs, stdout, stderr, environment)
	case "stop":
		return runDeliverStop(ctx, subcommandArgs, stdout, stderr, environment)
	default:
		fmt.Fprintf(stderr, "roundfix: unknown deliver command %q\n", subcommand)
		fmt.Fprintln(stderr, "Run 'roundfix deliver --help' for usage.")
		return exitPreflight
	}
}

func runDeliverRetry(ctx context.Context, args []string, stdout, stderr io.Writer, environment commandEnvironment) int {
	specSlug, err := parseDeliverRetry(args)
	if err != nil {
		return printDeliverFailure("retry", err, stderr)
	}
	loaded, specsRoot, err := loadDeliveryCommand(ctx, environment, stderr)
	if err != nil {
		return printDeliverFailure("retry", err, stderr)
	}
	if err := specsRoot.RequirePresent(); err != nil {
		return printDeliverFailure("retry", err, stderr)
	}
	archiveRoot := spec.ArchiveSpecRoot(specsRoot.Path, specsRoot.BuiltInRoot)
	recordPath := spec.ArchiveRecordPath(archiveRoot, specSlug)
	if _, err := os.Lstat(recordPath); err == nil {
		archived, err := spec.ReadArchivedSpec(archiveRoot, specSlug)
		if err != nil {
			return printDeliverFailure("retry", fmt.Errorf("read archive for Spec %q: %w", specSlug, err), stderr)
		}
		if archived.Record.Disposition == spec.ArchiveCancelled {
			return printDeliverFailure("retry", fmt.Errorf("Spec %q is cancelled in %s; a cancelled Spec is never delivered", specSlug, archived.Path), stderr)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return printDeliverFailure("retry", fmt.Errorf("inspect archive record for Spec %q: %w", specSlug, err), stderr)
	}
	runStore, err := store.Open(ctx, loaded.HomeDir)
	if err != nil {
		return printDeliverFailure("retry", err, stderr)
	}
	storeClosed := false
	defer func() {
		if !storeClosed {
			_ = runStore.Close()
		}
	}()
	closeStore := func() error {
		if err := runStore.Close(); err != nil {
			return fmt.Errorf("close Run Database after retrying Delivery Queue item: %w", err)
		}
		storeClosed = true
		return nil
	}

	queue, found, err := runStore.DeliveryQueue(ctx, loaded.GitRoot)
	if err != nil {
		reason := fmt.Errorf("retry Delivery Queue item %q: read queue: %w", specSlug, err)
		return printDeliverRetryRefusal(ctx, runStore, loaded.GitRoot, specSlug, reason, stderr)
	} else if !found {
		reason := fmt.Errorf("retry Delivery Queue item %q: %w", specSlug, missingDeliveryQueue(ctx, runStore, loaded.GitRoot))
		return printDeliverRetryRefusal(ctx, runStore, loaded.GitRoot, specSlug, reason, stderr)
	}

	dependencies := commandDependenciesForContext(ctx)
	engine := dependencies.newDeliveryEngine(runStore, loaded)
	if engine == nil {
		return printDeliverFailure("retry", errors.New("Delivery Engine is required"), stderr)
	}
	result, err := engine.Retry(ctx, loaded.GitRoot, specSlug)
	if err != nil {
		return printDeliverRetryRefusal(ctx, runStore, loaded.GitRoot, specSlug, err, stderr)
	}

	var reviewNotice string
	if result.Stage == store.DeliveryStageReviewing {
		for _, item := range queue.Items {
			if item.SpecSlug == specSlug {
				reviewNotice = reviewLineageNotice(ctx, dependencies.reviewSpecGitRunner, loaded, specSlug, item.Worktree)
				break
			}
		}
	}

	if result.OwnerPID > 0 {
		ownerState := "is not running"
		if store.ProcessAlive(result.OwnerPID) {
			if dependencies.ownerProcesses == nil {
				return printDeliverFailure("retry", errors.New("Delivery Queue owner process controller is required"), stderr)
			}
			proofErr := dependencies.ownerProcesses.ProveOwner(ctx, result.OwnerPID, result.OwnerIdentity)
			switch {
			case proofErr == nil && store.ProcessAlive(result.OwnerPID):
				if err := closeStore(); err != nil {
					return printDeliverFailure("retry", err, stderr)
				}
				printDeliverRetryResult(stdout, specSlug, result)
				if reviewNotice != "" {
					fmt.Fprintln(stdout, reviewNotice)
				}
				fmt.Fprintf(stdout, "Handed %s to Delivery Queue owner PID %d.\n", specSlug, result.OwnerPID)
				return exitOK
			case proofErr == nil:
				// The process exited between the liveness check and identity proof.
			case errors.Is(proofErr, store.ErrOwnerProcessIdentityUnproven):
				ownerState = "has a different process identity"
			default:
				return printDeliverFailure("retry", proofErr, stderr)
			}
		}
		released, releaseErr := runStore.ReleaseDeliveryQueueOwner(
			ctx,
			loaded.GitRoot,
			result.OwnerPID,
			result.OwnerIdentity,
		)
		if releaseErr != nil {
			return printDeliverFailure("retry", releaseErr, stderr)
		}
		if !released {
			return printDeliverFailure("retry", errors.New("Delivery Queue owner changed while retry was checking it"), stderr)
		}
		fmt.Fprintf(
			stderr,
			"roundfix: Delivery Queue owner PID %d %s; reclaimed its owner record.\n",
			result.OwnerPID,
			ownerState,
		)
	}
	var before store.DeliveryQueueItem
	for _, item := range queue.Items {
		if item.SpecSlug == specSlug {
			before = item
			break
		}
	}
	var ownerReport bytes.Buffer
	startCode := dependencies.startDeliveryOwner(ctx, loaded, environment, &ownerReport, stderr)
	proof, err := proveDeliveryRetryOwner(ctx, runStore, loaded.GitRoot, before, result.Stage, startCode, dependencies.ownerProcesses)
	if err != nil {
		return printDeliverFailure("retry", err, stderr)
	}
	if !proof.Proven {
		current, found, err := runStore.DeliveryQueue(ctx, loaded.GitRoot)
		if err != nil {
			return printDeliverFailure("retry", err, stderr)
		}
		if !found {
			return printDeliverFailure("retry", errors.New("Delivery Queue disappeared after retry"), stderr)
		}
		fmt.Fprintf(stderr, "Retry failed\n\nReason:\n  %s\n", proof.Reason)
		for _, item := range current.Items {
			if item.SpecSlug == specSlug {
				blocker := item.Blocker
				if blocker == "" {
					blocker = "-"
				}
				fmt.Fprintf(stderr, "\nItem:\n  stage: %s; blocker: %s\n", item.Stage, blocker)
				break
			}
		}
		if len(result.CarriedFrom.Runs) > 0 {
			fmt.Fprint(stderr, "\nCarried forward:\n")
			for _, carried := range result.CarriedFrom.Runs {
				fmt.Fprintf(stderr, "  Run %s: %s\n", carried.RunID, strings.Join(carried.Carried, ", "))
			}
		}
		next := "roundfix deliver status"
		if proof.Reparked {
			next = "roundfix deliver retry " + specSlug
		}
		fmt.Fprintf(stderr, "\nNext:\n  %s\n", next)
		return exitPreflight
	}
	if err := closeStore(); err != nil {
		return printDeliverFailure("retry", err, stderr)
	}
	printDeliverRetryResult(stdout, specSlug, result)
	if reviewNotice != "" {
		fmt.Fprintln(stdout, reviewNotice)
	}
	fmt.Fprint(stdout, ownerReport.String())
	return exitOK
}

type retryOwnerProof struct {
	Proven   bool
	Reason   string
	Reparked bool
}

func proveDeliveryRetryOwner(ctx context.Context, runStore *store.Store, gitRoot string, before store.DeliveryQueueItem, retried store.DeliveryStage, startCode int, controller OwnerProcessController) (retryOwnerProof, error) {
	queue, found, err := runStore.DeliveryQueue(ctx, gitRoot)
	if err != nil {
		return retryOwnerProof{}, fmt.Errorf("read Delivery Queue after retry start: %w", err)
	}
	if !found {
		return retryOwnerProof{}, errors.New("Delivery Queue disappeared after retry start")
	}
	proof := retryOwnerProof{}
	if startCode != exitOK {
		proof.Reason = "the Queue Owner did not start"
	}
	if startCode == exitOK {
		canAdvance := false
		for _, item := range queue.Items {
			if item.Stage != store.DeliveryStageMerged && item.Stage != store.DeliveryStageParked {
				canAdvance = true
				break
			}
		}
		if !canAdvance {
			return retryOwnerProof{Proven: true}, nil
		}
		proof.Reason = "no Queue Owner holds the Delivery Queue after the start"
	}
	if queue.OwnerPID > 0 {
		state := "is not running"
		if store.ProcessAlive(queue.OwnerPID) {
			var proofErr error
			if controller == nil {
				proofErr = errors.New("Delivery Queue owner process controller is required")
			} else {
				proofErr = controller.ProveOwner(ctx, queue.OwnerPID, queue.OwnerIdentity)
			}
			switch {
			case proofErr == nil && store.ProcessAlive(queue.OwnerPID):
				if startCode == exitOK {
					return retryOwnerProof{Proven: true}, nil
				}
				return proof, nil
			case proofErr == nil:
			case errors.Is(proofErr, store.ErrOwnerProcessIdentityUnproven):
				state = "has a different process identity"
			default:
				proof.Reason = fmt.Sprintf("Queue Owner PID %d could not be checked: %v", queue.OwnerPID, proofErr)
				return proof, nil
			}
		}
		if startCode == exitOK {
			proof.Reason = fmt.Sprintf("Queue Owner PID %d %s", queue.OwnerPID, state)
		}
		if _, err := runStore.ReleaseDeliveryQueueOwner(ctx, gitRoot, queue.OwnerPID, queue.OwnerIdentity); err != nil {
			return proof, fmt.Errorf("release gone owner after retry: %w", err)
		}
	}
	proof.Reparked, err = runStore.RevertDeliveryQueueItemRetry(ctx, gitRoot, before, retried)
	if err != nil {
		return proof, fmt.Errorf("park item again after retry: %w", err)
	}
	return proof, nil
}

func missingDeliveryQueue(ctx context.Context, runStore *store.Store, gitRoot string) error {
	reason := fmt.Errorf("Delivery Queue for repository %q does not exist", gitRoot)
	worktrees, err := runStore.DeliveryQueueItemWorktrees(ctx)
	if err != nil {
		return reason
	}
	resolvedRoot := roundconfig.CanonicalizeResolvedPath(gitRoot)
	for _, item := range worktrees {
		if item.GitRoot != gitRoot && roundconfig.CanonicalizeResolvedPath(item.Worktree) == resolvedRoot {
			return fmt.Errorf("%w; this checkout is the item worktree of %s in the Delivery Queue of %q; run the command in %q", reason, item.SpecSlug, item.GitRoot, item.GitRoot)
		}
	}
	return reason
}

func printDeliverRetryRefusal(ctx context.Context, runStore *store.Store, gitRoot, specSlug string, err error, stderr io.Writer) int {
	fmt.Fprintf(stderr, "Retry refused\n\nReason:\n  %s\n", err)
	queue, found, readErr := runStore.DeliveryQueue(ctx, gitRoot)
	if readErr == nil && found {
		for _, item := range queue.Items {
			if item.SpecSlug == specSlug {
				fmt.Fprintf(stderr, "\nItem:\n  stage: %s; blocker: %s\n", item.Stage, item.Blocker)
				break
			}
		}
	}
	fmt.Fprint(stderr, "\nNo side effects:\n  Roundfix did not change the Delivery Queue item, start a queue owner, commit, or push.\n")
	return exitPreflight
}

func printDeliverRetryResult(stdout io.Writer, specSlug string, result delivery.RetryResult) {
	if result.Merge.Merged {
		fmt.Fprintf(stdout, "Merged outside the queue: %s; merge commit %s\n", result.Merge.Evidence, result.Merge.MergeCommit)
	}
	for _, carried := range result.CarriedFrom.Runs {
		fmt.Fprintf(
			stdout,
			"Carried forward from Run %s: %s\n",
			carried.RunID,
			strings.Join(carried.Carried, ", "),
		)
	}
	fmt.Fprintf(stdout, "Retried %s: %s -> %s\n", specSlug, result.Blocker, result.Stage)
}

func runDeliverStart(ctx context.Context, args []string, stdout, stderr io.Writer, environment commandEnvironment) int {
	options, err := parseDeliverStart(args)
	if err != nil {
		return printDeliverFailure("start", err, stderr)
	}
	loaded, specsRoot, err := loadDeliveryCommand(ctx, environment, stderr)
	if err != nil {
		return printDeliverFailure("start", err, stderr)
	}
	if err := specsRoot.RequirePresent(); err != nil {
		return printDeliverFailure("start", err, stderr)
	}
	graphs := make([]*spec.Graph, 0, len(options.Slugs))
	for _, slug := range options.Slugs {
		graph, err := spec.Load(specsRoot.Path, slug)
		if err != nil {
			return printDeliverFailure("start", err, stderr)
		}
		graphs = append(graphs, graph)
	}
	if err := validateDeliveryPrerequisites(specsRoot, graphs); err != nil {
		return printDeliverFailure("start", err, stderr)
	}
	git := preflight.ExecGitRunner{}
	defaultBranch := preflight.DetectDefaultBranch(ctx, loaded.GitRoot, "", git)
	remote := strings.TrimSpace(loaded.Config.Watch.PushRemote)
	if remote == "" {
		remote = "origin"
	}
	base := ""
	if defaultBranch.Source != preflight.DefaultBranchUndetermined {
		base = remote + "/" + defaultBranch.Name
	}
	continuedBranches := make(map[string]string)
	for _, slug := range options.Slugs {
		branches, err := existingItemBranches(ctx, git, loaded.GitRoot, base, slug)
		if err != nil {
			return printDeliverFailure("start", err, stderr)
		}
		if len(branches) > 1 {
			return printDeliverFailure("start", ambiguousItemBranches(slug, base, branches), stderr)
		}
		if len(branches) == 1 {
			continuedBranches[slug] = branches[0]
		}
	}
	var authorizationRefusals []string
	for _, slug := range options.Slugs {
		if reasons := deliveryAuthorizationReasons(ctx, loaded, specsRoot, slug); len(reasons) > 0 {
			authorizationRefusals = append(authorizationRefusals, fmt.Sprintf("%s: %s", slug, strings.Join(reasons, "; ")))
		}
	}
	if len(authorizationRefusals) > 0 {
		return printDeliverFailure(
			"start",
			fmt.Errorf("Delivery Queue contains Specs without delivery authority:\n  %s\nRun 'roundfix deliver plan %s' to inspect the prepared queue", strings.Join(authorizationRefusals, "\n  "), strings.Join(options.Slugs, " ")),
			stderr,
		)
	}

	namedSlugs := make(map[string]bool, len(options.Slugs))
	for _, slug := range options.Slugs {
		namedSlugs[slug] = true
	}
	var specRefusals []string
	var firstRefusingSlug string
	for _, graph := range graphs {
		waitsForNamedSpec := false
		for _, required := range graph.Requires {
			if namedSlugs[required] {
				waitsForNamedSpec = true
				break
			}
		}
		if waitsForNamedSpec {
			continue
		}
		slug := graph.Spec.Slug
		findings, err := strictSpecFindings(specsRoot.Path, loaded.GitRoot, slug)
		if err != nil {
			return printDeliverFailure("start", err, stderr)
		}
		if codes := findingCodes(findings); len(codes) > 0 {
			if firstRefusingSlug == "" {
				firstRefusingSlug = slug
			}
			specRefusals = append(specRefusals, slug+": "+strings.Join(codes, ", "))
		}
	}
	if len(specRefusals) > 0 {
		return printDeliverFailure("start", fmt.Errorf("Delivery Queue contains Specs that spec check refuses:\n  %s\nRun 'roundfix spec check %s --strict' to see each finding", strings.Join(specRefusals, "\n  "), firstRefusingSlug), stderr)
	}

	var readinessRefusals []string
	for _, result := range commandDependenciesForContext(ctx).deliveryReadiness(ctx, loaded) {
		if result.Status != CheckStatusFailed {
			continue
		}
		detail := result.Detail
		if codeAt := strings.Index(detail, "DR-"); codeAt >= 0 {
			detail = detail[codeAt:]
		}
		if result.NextAction != "" {
			detail += "; next: " + result.NextAction
		}
		readinessRefusals = append(readinessRefusals, result.Name+": "+detail)
	}
	if len(readinessRefusals) > 0 {
		return printDeliverFailure("start", fmt.Errorf("Delivery Queue cannot publish from this machine:\n  %s", strings.Join(readinessRefusals, "\n  ")), stderr)
	}

	runStore, err := store.Open(ctx, loaded.HomeDir)
	if err != nil {
		return printDeliverFailure("start", err, stderr)
	}
	if err := releaseGoneDeliveryQueueOwner(ctx, runStore, loaded.GitRoot); err != nil {
		_ = runStore.Close()
		return printDeliverFailure("start", err, stderr)
	}
	limits := store.DeliveryQueueLimits{MaxRetries: options.MaxRetries, MaxTokens: options.MaxTokens}
	if options.MaxDuration > 0 {
		limits.Deadline = time.Now().UTC().Add(options.MaxDuration).Truncate(time.Second)
	}
	queue, err := runStore.CreateDeliveryQueueWithLimits(ctx, loaded.GitRoot, options.Slugs, limits)
	if err != nil {
		_ = runStore.Close()
		return printDeliverFailure("start", err, stderr)
	}
	runRetentionAtStart(ctx, runStore, loaded, stderr)
	if err := runStore.Close(); err != nil {
		return printDeliverFailure("start", fmt.Errorf("close Run Database after recording Delivery Queue: %w", err), stderr)
	}
	for _, slug := range options.Slugs {
		if branch := continuedBranches[slug]; branch != "" {
			fmt.Fprintf(stdout, "Continuing item branch %s for %s\n", branch, slug)
		}
	}
	printDeliveryLimits(stdout, queue.Limits, loaded.Config.Delivery.ReviewConcurrency)
	return commandDependenciesForContext(ctx).startDeliveryOwner(ctx, loaded, environment, stdout, stderr)
}

func releaseGoneDeliveryQueueOwner(ctx context.Context, runStore *store.Store, gitRoot string) error {
	existing, found, err := runStore.DeliveryQueue(ctx, gitRoot)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	if gone, _ := store.OwnerGone(ctx, existing.OwnerPID, existing.OwnerIdentity); !gone {
		return nil
	}
	released, err := runStore.ReleaseDeliveryQueueOwner(ctx, gitRoot, existing.OwnerPID, existing.OwnerIdentity)
	if err != nil {
		return err
	}
	if !released {
		return errors.New("Delivery Queue owner changed while start was checking it")
	}
	return nil
}

func runDeliverStatus(ctx context.Context, args []string, stdout, stderr io.Writer, environment commandEnvironment) int {
	if err := parseDeliverNoArgs("status", args); err != nil {
		return printDeliverFailure("status", err, stderr)
	}
	loaded, _, err := loadDeliveryCommand(ctx, environment, stderr)
	if err != nil {
		return printDeliverFailure("status", err, stderr)
	}
	runStore, err := store.OpenReader(ctx, loaded.HomeDir)
	if err != nil {
		return printDeliverFailure("status", err, stderr)
	}
	defer func() {
		_ = runStore.Close()
	}()
	queue, found, err := runStore.DeliveryQueue(ctx, loaded.GitRoot)
	if err != nil {
		return printDeliverFailure("status", err, stderr)
	}
	if !found {
		return printDeliverFailure("status", missingDeliveryQueue(ctx, runStore, loaded.GitRoot), stderr)
	}
	for _, item := range queue.Items {
		blocker := item.Blocker
		if blocker == "" {
			blocker = "-"
		}
		itemWorktree := item.Worktree
		if itemWorktree == "" {
			itemWorktree = "-"
		}
		fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\n", item.SpecSlug, item.Stage, blocker, itemWorktree)
	}
	for _, item := range queue.Items {
		if item.Warning != "" {
			fmt.Fprintf(stdout, "Warning: %s %s\n", item.SpecSlug, item.Warning)
		}
	}
	for _, item := range queue.Items {
		if item.Stage == store.DeliveryStageParked || item.Stage == store.DeliveryStageReviewing {
			if line := reviewLineageNotice(ctx, commandDependenciesForContext(ctx).reviewSpecGitRunner, loaded, item.SpecSlug, item.Worktree); line != "" {
				fmt.Fprintln(stdout, line)
			}
		}
	}
	printDeliveryCorrectionSigns(ctx, loaded, queue, stdout)
	ownerLine, ownerLive := deliveryOwnerLine(ctx, queue, commandDependenciesForContext(ctx).ownerProcesses, stderr)
	if ownerLine != "" {
		fmt.Fprintln(stdout, ownerLine)
	}
	if ownerLive {
		printDeliveryTurns(loaded, queue, stdout, stderr)
	}
	runLines, err := deliveryRunLines(ctx, runStore, loaded.GitRoot, queue)
	if err != nil {
		return printDeliverFailure("status", err, stderr)
	}
	for _, line := range runLines {
		fmt.Fprintln(stdout, line)
	}
	decisionLines, err := deliveryDecisionLines(ctx, runStore, loaded.GitRoot, queue)
	if err != nil {
		return printDeliverFailure("status", err, stderr)
	}
	for _, line := range renderDeliveryDecisionLines(decisionLines) {
		fmt.Fprintln(stdout, line)
	}
	for _, item := range queue.Items {
		if item.Stage == store.DeliveryStageParked && item.Blocker != delivery.BlockerQueueTokenCeiling {
			park := delivery.ClassifyPark(queue, item)
			fmt.Fprintf(stdout, "Park: %s %s: %s\n", item.SpecSlug, park.Class, park.Next)
		}
	}
	report, err := runStore.DeliveryQueueTokenUsage(ctx, loaded.GitRoot)
	if err != nil {
		return printDeliverFailure("status", err, stderr)
	}
	printMachineVerificationStatus(ctx, loaded, stdout, stderr)
	ids, err := runStore.DeliveryQueueRunIDs(ctx, loaded.GitRoot)
	if err != nil {
		return printDeliverFailure("status", err, stderr)
	}
	var reviews strings.Builder
	for _, id := range ids {
		usage, err := runStore.RunTokenUsage(ctx, id)
		if err != nil {
			return printDeliverFailure("status", err, stderr)
		}
		details, err := readUsageDetails(ctx, runStore, id, usage.Total)
		if err != nil {
			return printDeliverFailure("status", err, stderr)
		}
		if details.stages != "" {
			fmt.Fprintf(stdout, "Run %s:\n%s", id, details.stages)
		}
		reviews.WriteString(details.review)
	}
	printDeliveryLimits(stdout, queue.Limits, loaded.Config.Delivery.ReviewConcurrency)
	printDeliveryUsage(stdout, report.Total)
	fmt.Fprint(stdout, reviews.String())
	if question, found := delivery.PendingQuestionFor(queue); found {
		fmt.Fprintf(stdout, "Pending question: %s parked %s\n", question.SpecSlug, question.Blocker)
		fmt.Fprintf(stdout, "Answer: %s\n", question.Answer)
		if question.Waiting > 0 {
			fmt.Fprintf(stdout, "Waiting behind it: %d parked item(s)\n", question.Waiting)
		}
	}
	return exitOK
}

func deliveryOwnerLine(ctx context.Context, queue store.DeliveryQueue, controller OwnerProcessController, stderr io.Writer) (string, bool) {
	canAdvance := 0
	for _, item := range queue.Items {
		if item.Stage != store.DeliveryStageMerged && item.Stage != store.DeliveryStageParked {
			canAdvance++
		}
	}
	if canAdvance == 0 {
		return "", false
	}
	if queue.OwnerPID <= 0 {
		return fmt.Sprintf("Owner: Delivery Queue has no recorded owner and %d item(s) can still advance; run roundfix deliver resume", canAdvance), false
	}

	state := "is not running"
	if store.ProcessAlive(queue.OwnerPID) {
		var proofErr error
		if controller == nil {
			proofErr = errors.New("Delivery Queue owner process controller is required")
		} else {
			proofErr = controller.ProveOwner(ctx, queue.OwnerPID, queue.OwnerIdentity)
		}
		switch {
		case proofErr == nil && store.ProcessAlive(queue.OwnerPID):
			return "", true
		case proofErr == nil:
			// The process exited between the liveness check and identity proof.
		case errors.Is(proofErr, store.ErrOwnerProcessIdentityUnproven):
			state = "has a different process identity"
		default:
			fmt.Fprintf(stderr, "roundfix: Delivery Queue owner PID %d could not be checked: %v\n", queue.OwnerPID, proofErr)
			return "", false
		}
	}
	return fmt.Sprintf("Owner: Delivery Queue owner PID %d %s; run roundfix deliver resume", queue.OwnerPID, state), false
}

func printDeliveryLimits(output io.Writer, limits store.DeliveryQueueLimits, reviewConcurrency int) {
	deadline := "none"
	if !limits.Deadline.IsZero() {
		deadline = limits.Deadline.UTC().Format(time.RFC3339)
	}
	retries := "none"
	if limits.MaxRetries > 0 {
		retries = strconv.Itoa(limits.MaxRetries)
	}
	tokens := "none"
	if limits.MaxTokens > 0 {
		tokens = strconv.FormatInt(limits.MaxTokens, 10)
	}
	fmt.Fprintf(
		output,
		"Limits: deadline %s, retries per item %s, concurrency 1, review concurrency %d, tokens %s\n",
		deadline,
		retries,
		reviewConcurrency,
		tokens,
	)
}

func runDeliverResume(ctx context.Context, args []string, stdout, stderr io.Writer, environment commandEnvironment) int {
	if err := parseDeliverNoArgs("resume", args); err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	loaded, _, err := loadDeliveryCommand(ctx, environment, stderr)
	if err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	runStore, err := store.Open(ctx, loaded.HomeDir)
	if err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	defer func() {
		_ = runStore.Close()
	}()
	queue, found, err := runStore.DeliveryQueue(ctx, loaded.GitRoot)
	if err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	if !found {
		return printDeliverFailure("resume", missingDeliveryQueue(ctx, runStore, loaded.GitRoot), stderr)
	}
	if queue.OwnerPID > 0 {
		ownerState := "is not running"
		if store.ProcessAlive(queue.OwnerPID) {
			controller := commandDependenciesForContext(ctx).ownerProcesses
			if controller == nil {
				return printDeliverFailure("resume", errors.New("Delivery Queue owner process controller is required"), stderr)
			}
			proofErr := controller.ProveOwner(ctx, queue.OwnerPID, queue.OwnerIdentity)
			switch {
			case proofErr == nil && store.ProcessAlive(queue.OwnerPID):
				return printDeliverFailure("resume", fmt.Errorf("Delivery Queue already has owner PID %d; run 'roundfix deliver stop' first", queue.OwnerPID), stderr)
			case proofErr == nil:
				// The process exited between the liveness check and identity proof.
			case errors.Is(proofErr, store.ErrOwnerProcessIdentityUnproven):
				ownerState = "has a different process identity"
			default:
				return printDeliverFailure("resume", proofErr, stderr)
			}
		}
		released, releaseErr := runStore.ReleaseDeliveryQueueOwner(ctx, loaded.GitRoot, queue.OwnerPID, queue.OwnerIdentity)
		if releaseErr != nil {
			return printDeliverFailure("resume", releaseErr, stderr)
		}
		if !released {
			return printDeliverFailure("resume", errors.New("Delivery Queue owner changed while resume was checking it"), stderr)
		}
		fmt.Fprintf(stderr, "roundfix: Delivery Queue owner PID %d %s; reclaimed its owner record.\n", queue.OwnerPID, ownerState)
	}
	return commandDependenciesForContext(ctx).startDeliveryOwner(ctx, loaded, environment, stdout, stderr)
}

func runDeliverStop(ctx context.Context, args []string, stdout, stderr io.Writer, environment commandEnvironment) int {
	if err := parseDeliverNoArgs("stop", args); err != nil {
		return printDeliverFailure("stop", err, stderr)
	}
	loaded, _, err := loadDeliveryCommand(ctx, environment, stderr)
	if err != nil {
		return printDeliverFailure("stop", err, stderr)
	}
	runStore, err := store.Open(ctx, loaded.HomeDir)
	if err != nil {
		return printDeliverFailure("stop", err, stderr)
	}
	defer func() {
		_ = runStore.Close()
	}()
	queue, found, err := runStore.DeliveryQueue(ctx, loaded.GitRoot)
	if err != nil {
		return printDeliverFailure("stop", err, stderr)
	}
	if !found {
		return printDeliverFailure("stop", missingDeliveryQueue(ctx, runStore, loaded.GitRoot), stderr)
	}
	if queue.OwnerPID == 0 {
		fmt.Fprintln(stdout, "Delivery Queue owner is not running.")
		return exitOK
	}
	controller := commandDependenciesForContext(ctx).ownerProcesses
	if controller == nil {
		return printDeliverFailure("stop", errors.New("Delivery Queue owner process controller is required"), stderr)
	}
	if err := controller.ProveOwner(ctx, queue.OwnerPID, queue.OwnerIdentity); err != nil {
		return printDeliverFailure("stop", err, stderr)
	}
	if _, err := controller.TerminateTreeAndWait(ctx, queue.OwnerPID, queue.OwnerIdentity); err != nil {
		return printDeliverFailure("stop", err, stderr)
	}
	released, err := runStore.ReleaseDeliveryQueueOwner(context.WithoutCancel(ctx), loaded.GitRoot, queue.OwnerPID, queue.OwnerIdentity)
	if err != nil {
		return printDeliverFailure("stop", err, stderr)
	}
	if !released {
		current, currentFound, readErr := runStore.DeliveryQueue(ctx, loaded.GitRoot)
		if readErr != nil {
			return printDeliverFailure("stop", readErr, stderr)
		}
		if currentFound && current.OwnerPID != 0 {
			return printDeliverFailure("stop", errors.New("Delivery Queue owner changed while stop was in progress"), stderr)
		}
	}
	fmt.Fprintf(stdout, "Stopped Delivery Queue owner PID %d.\n", queue.OwnerPID)
	return exitOK
}

func runDeliveryOwner(
	ctx context.Context,
	args []string,
	_ io.Writer,
	stderr io.Writer,
	detachChild *detachChild,
	environment commandEnvironment,
) int {
	if err := parseDeliverNoArgs("resume", args); err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	loaded, _, err := loadDeliveryCommand(ctx, environment, stderr)
	if err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	runStore, err := store.Open(ctx, loaded.HomeDir)
	if err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	defer func() {
		_ = runStore.Close()
	}()

	pid := os.Getpid()
	identity, err := store.OwnerProcessIdentity(ctx, pid)
	if err != nil {
		return printDeliverFailure("resume", fmt.Errorf("read Delivery Queue owner identity: %w", err), stderr)
	}
	if err := runStore.ClaimDeliveryQueueOwner(ctx, loaded.GitRoot, pid, identity); err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	defer func() {
		// An owner that fails or panics while an item can still advance keeps
		// its record so status, resume, retry and start can prove it gone.
		_, _ = runStore.ReleaseIdleDeliveryQueueOwner(context.WithoutCancel(ctx), loaded.GitRoot, pid, identity)
	}()

	artifactDir, err := roundconfig.ValidateArtifactDirectory(loaded.Config.Defaults.ArtifactDir, loaded.GitRoot, loaded.HomeDir)
	if err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	ownerID := deliveryOwnerID(loaded.GitRoot, pid)
	consoleLog := filepath.Join(artifactDir, "delivery", ownerID, "console.log")
	if err := detachChild.reportStarted(ownerID, consoleLog); err != nil {
		return printDeliverFailure("resume", err, stderr)
	}
	engine := commandDependenciesForContext(ctx).newDeliveryEngine(runStore, loaded)
	if engine == nil {
		return printDeliverFailure("resume", errors.New("Delivery Engine is required"), stderr)
	}
	for {
		if _, err := engine.Run(ctx, loaded.GitRoot); err != nil {
			return printDeliverFailure("resume", err, stderr)
		}
		released, err := runStore.ReleaseIdleDeliveryQueueOwner(ctx, loaded.GitRoot, pid, identity)
		if err != nil {
			return printDeliverFailure("resume", err, stderr)
		}
		if released {
			return exitOK
		}
	}
}

func startDetachedDeliveryOwner(
	ctx context.Context,
	loaded roundconfig.Loaded,
	environment commandEnvironment,
	stdout, stderr io.Writer,
) int {
	req := commandRequest{name: "deliver", artifactDir: loaded.Config.Defaults.ArtifactDir}
	return runDetachedCommandWithReport(
		[]string{"deliver", "resume"},
		req,
		loaded,
		stdout,
		stderr,
		environment.environ,
		environment.workDir,
		environment.dependencies.detachTimeouts,
		printDetachedDeliveryReport,
	)
}

func printDetachedDeliveryReport(stdout io.Writer, ownerID string, consoleLog string) {
	fmt.Fprintf(stdout, "Delivery Owner: %s\n", ownerID)
	fmt.Fprintf(stdout, "Console Log: %s\n", consoleLog)
	fmt.Fprintln(stdout, "Status: roundfix deliver status")
	fmt.Fprintln(stdout, "Stop: roundfix deliver stop")
}

func deliveryOwnerID(gitRoot string, pid int) string {
	digest := sha256.Sum256([]byte(filepath.Clean(gitRoot)))
	return fmt.Sprintf("delivery-%x-%d", digest[:6], pid)
}

func loadDeliveryCommand(
	ctx context.Context,
	environment commandEnvironment,
	stderr io.Writer,
) (roundconfig.Loaded, roundconfig.SpecsRoot, error) {
	if err := ctx.Err(); err != nil {
		return roundconfig.Loaded{}, roundconfig.SpecsRoot{}, err
	}
	loaded, err := loadCommandConfig(environment, stderr)
	if err != nil {
		return roundconfig.Loaded{}, roundconfig.SpecsRoot{}, err
	}
	if strings.TrimSpace(loaded.GitRoot) == "" {
		return roundconfig.Loaded{}, roundconfig.SpecsRoot{}, errors.New("deliver requires a git repository working tree")
	}
	specsRoot, err := roundconfig.ResolveSpecsRootOrAbsent(loaded, loaded.GitRoot)
	if err != nil {
		return roundconfig.Loaded{}, roundconfig.SpecsRoot{}, err
	}
	return loaded, specsRoot, nil
}

func parseDeliverStart(args []string) (deliverStartOptions, error) {
	fs := flagSet("deliver start")
	var options deliverStartOptions
	fs.DurationVar(&options.MaxDuration, "max-duration", 0, "maximum queue duration")
	fs.IntVar(&options.MaxRetries, "max-retries", 0, "maximum retries per item")
	fs.Int64Var(&options.MaxTokens, "max-tokens", 0, "maximum queue tokens")
	if err := fs.Parse(hoistCommandFlags(args, deliverStartValueFlags)); err != nil {
		return deliverStartOptions{}, validationError{message: err.Error()}
	}
	setFlags := make(map[string]bool, len(deliverStartValueFlags))
	fs.Visit(func(flag *flag.Flag) {
		setFlags[flag.Name] = true
	})
	if setFlags["max-duration"] && options.MaxDuration <= 0 {
		return deliverStartOptions{}, validationError{message: "max-duration must be greater than zero"}
	}
	if setFlags["max-retries"] && options.MaxRetries < 1 {
		return deliverStartOptions{}, validationError{message: "max-retries must be at least 1"}
	}
	if setFlags["max-tokens"] && options.MaxTokens < 1 {
		return deliverStartOptions{}, validationError{message: "max-tokens must be at least 1"}
	}
	options.Slugs = fs.Args()
	if len(options.Slugs) == 0 {
		return deliverStartOptions{}, validationError{message: "missing required Spec slug; pass roundfix deliver start <slug>..."}
	}
	for index := range options.Slugs {
		options.Slugs[index] = strings.TrimSpace(options.Slugs[index])
		if options.Slugs[index] == "" {
			return deliverStartOptions{}, validationError{message: "Spec slug cannot be empty"}
		}
	}
	return options, nil
}

func parseDeliverRetry(args []string) (string, error) {
	fs := flagSet("deliver retry")
	if err := fs.Parse(hoistCommandFlags(args, nil)); err != nil {
		return "", validationError{message: err.Error()}
	}
	slugs := fs.Args()
	if len(slugs) == 0 {
		return "", validationError{message: "missing required Spec slug; pass roundfix deliver retry <slug>"}
	}
	if len(slugs) > 1 {
		return "", validationError{message: fmt.Sprintf("unexpected argument %q", slugs[1])}
	}
	specSlug := strings.TrimSpace(slugs[0])
	if specSlug == "" {
		return "", validationError{message: "Spec slug cannot be empty"}
	}
	return specSlug, nil
}

func parseDeliverNoArgs(subcommand string, args []string) error {
	fs := flagSet("deliver " + subcommand)
	if err := fs.Parse(hoistCommandFlags(args, nil)); err != nil {
		return validationError{message: err.Error()}
	}
	if remaining := fs.Args(); len(remaining) > 0 {
		return validationError{message: fmt.Sprintf("unexpected argument %q", remaining[0])}
	}
	return nil
}

func printDeliverFailure(subcommand string, err error, stderr io.Writer) int {
	printPreflightFailure("deliver "+subcommand, err, stderr)
	return exitPreflight
}

func validateDeliveryPrerequisites(root roundconfig.SpecsRoot, graphs []*spec.Graph) error {
	bySlug := make(map[string]*spec.Graph, len(graphs))
	archiveRoot := spec.ArchiveSpecRoot(root.Path, root.BuiltInRoot)
	for _, graph := range graphs {
		bySlug[graph.Spec.Slug] = graph
		for _, required := range graph.Requires {
			found := false
			for _, directory := range []string{root.Path, archiveRoot} {
				info, err := os.Stat(filepath.Join(directory, required, "_prd.md"))
				if err == nil && !info.IsDir() {
					found = true
					break
				}
				if err != nil && !errors.Is(err, os.ErrNotExist) {
					return fmt.Errorf("resolve prerequisite %q: %w", required, err)
				}
			}
			if !found {
				archived, err := spec.ReadArchivedSpec(archiveRoot, required)
				if err != nil && !errors.Is(err, spec.ErrNotArchived) {
					return fmt.Errorf("resolve prerequisite %q: %w", required, err)
				}
				if err == nil && archived.Form == spec.ArchivedRecord && archived.Record.Disposition == spec.ArchiveCancelled {
					return fmt.Errorf("Delivery Queue Spec %s requires cancelled Spec %s", graph.Spec.Slug, required)
				}
				found = err == nil && archived.Form == spec.ArchivedRecord
			}
			if !found {
				return fmt.Errorf("Delivery Queue Spec %s requires unknown Spec %s", graph.Spec.Slug, required)
			}
		}
	}
	visited := make(map[string]bool)
	active := make(map[string]int)
	var path []string
	var visit func(string) error
	visit = func(slug string) error {
		if index, ok := active[slug]; ok {
			cycle := append(append([]string(nil), path[index:]...), slug)
			return fmt.Errorf("Delivery Queue Specs require each other in a cycle: %s", strings.Join(cycle, " -> "))
		}
		if visited[slug] || bySlug[slug] == nil {
			return nil
		}
		active[slug] = len(path)
		path = append(path, slug)
		for _, required := range bySlug[slug].Requires {
			if err := visit(required); err != nil {
				return err
			}
		}
		path = path[:len(path)-1]
		delete(active, slug)
		visited[slug] = true
		return nil
	}
	for _, graph := range graphs {
		if err := visit(graph.Spec.Slug); err != nil {
			return err
		}
	}
	return nil
}
