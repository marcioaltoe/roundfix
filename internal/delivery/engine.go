package delivery

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"roundfix/internal/config"
	"roundfix/internal/secretscan"
	"roundfix/internal/store"
)

const (
	BlockerRuntimeInfrastructure  = "runtime-infrastructure"
	BlockerRunUnresolved          = "run-unresolved"
	BlockerQAEnvironmentPartial   = "qa-environment-partial"
	BlockerReviewFindings         = "review-findings"
	BlockerReviewBlocked          = "review-blocked"
	BlockerReviewStale            = "review-stale"
	BlockerCorrectiveSpecRequired = "corrective-spec-required"
	BlockerGateFailed             = "gate-failed"
	BlockerChecksFailed           = "checks-failed"
	BlockerChecksTimeout          = "checks-timeout"
	BlockerUnauthorized           = "unauthorized"
	BlockerDefectClassUndeclared  = "defect-class-undeclared"
	BlockerDeliveryError          = "delivery-error"
	BlockerSecretFound            = "secret-found"
	BlockerItemWorktreeMissing    = "item-worktree-missing"
	BlockerRunBudgetExceeded      = "run-budget-exceeded"
	BlockerQueueDeadline          = "queue-deadline"
	BlockerQueueTokenCeiling      = "queue-token-ceiling"
	BlockerRevalidationFailed     = "revalidation-failed"
	BlockerFlakyCheck             = "flaky-check"
	BlockerPullRequestConflict    = "pull-request-conflict"
	BlockerPullRequestBehind      = "pull-request-behind"
	BlockerPrerequisiteUnmerged   = "prerequisite-unmerged"
	BlockerArchivedItemUnproven   = "archived-item-unproven"
)

// BaseUpdateLimit bounds the Base Updates one Engine makes for one item.
const BaseUpdateLimit = 3

const WarningLowDisk = "low-disk"

const WarningPremiseChanged = "premise-changed"

const cleanupWarningPrefix = "warning: cleanup failed"

// ErrItemWorktreeMissing reports that neither an item's recorded worktree nor
// its recorded branch remains available for resume.
var ErrItemWorktreeMissing = errors.New("item worktree and branch are missing")

const (
	defaultCheckTimeout     = config.DefaultDeliveryCheckTimeout
	defaultCheckInterval    = 15 * time.Second
	defaultTurnPollInterval = 30 * time.Second
)

// checksTimeoutBlocker is stored in the Run Database and printed by deliver
// status. It names the last successfully read pending members or merge state.
func checksTimeoutBlocker(timeout time.Duration, pending []string, mergeState string) string {
	blocker := fmt.Sprintf("%s: current-head checks not settled within %s %s", BlockerChecksTimeout, config.DeliveryCheckTimeoutKey, timeout.String())
	if len(pending) > 0 {
		return blocker + "; pending: " + strings.Join(pending, "; ")
	}
	if mergeState == "BLOCKED" || mergeState == "UNKNOWN" || mergeState == "BEHIND" {
		return blocker + "; merge state " + mergeState
	}
	return blocker
}

type RunOutcome string

const (
	RunOutcomeClean          RunOutcome = "clean"
	RunOutcomeUnresolved     RunOutcome = "unresolved"
	RunOutcomeBudgetExceeded RunOutcome = "budget-exceeded"
)

type ReviewPolicy string

const (
	ReviewPolicyEnabled ReviewPolicy = "enabled"
	ReviewPolicyNone    ReviewPolicy = "none"
)

type ReviewOutcome string

const (
	ReviewOutcomeReviewed ReviewOutcome = "reviewed"
	ReviewOutcomeFindings ReviewOutcome = "findings"
	ReviewOutcomeBlocked  ReviewOutcome = "blocked"
)

type TaskFailure struct {
	Task   string
	Reason string
}

type RunResult struct {
	RuntimeInfrastructure string
	QAEnvironmentPartial  bool
	RunID                 string
	Outcome               RunOutcome
	CandidateCommits      []string
	Reason                string
	FailedTasks           []TaskFailure
	SkippedTasks          []string
}

// RunUnresolvedBlocker describes the Tasks an unresolved Run failed or skipped.
func RunUnresolvedBlocker(result RunResult) string {
	var parts []string
	for _, failure := range result.FailedTasks {
		reason := []rune(strings.Join(strings.Fields(failure.Reason), " "))
		if len(reason) > 300 {
			reason = append(reason[:300], '…')
		}
		parts = append(parts, failure.Task+" failed: "+string(reason))
	}
	if len(result.SkippedTasks) > 0 {
		parts = append(parts, "skipped: "+strings.Join(result.SkippedTasks, ", "))
	}
	if len(parts) == 0 {
		return BlockerRunUnresolved
	}
	return BlockerRunUnresolved + ": " + strings.Join(parts, "; ")
}

type ReviewResult struct {
	Outcome       ReviewOutcome
	Head          string
	Reason        string
	ArchivedSpecs []string
}

type ArchiveResult struct {
	AlreadyArchived bool
	Parent          string
	Head            string
	ExactSpecMove   bool
}

type GateResult struct {
	Passed  bool
	Reason  string
	Blocker string
}

type Authorization struct {
	Operations []string
}

type Publication struct {
	Remote     string
	HeadBranch string
	BaseBranch string
	Title      string
	Body       string
}

type ItemState struct {
	QAOverride      bool
	Archived        bool
	UnfinishedTasks []string
	Head            string
}

type CarriedRun struct {
	RunID   string
	Carried []string
}

type CarryForwardResult struct {
	RunID string
	Runs  []CarriedRun
}

type Revalidation struct {
	NumberedFiles   NumberedFileReport
	Findings        []string // unique, sorted finding codes
	ChangedPremises []string // unique, sorted repository-relative paths
	ChangedBy       []string // the prior merge commits that changed at least one of them, in queue order
	OwnerWarning    string   // empty or the warning that the queue owner predates the item's starting main
}

// ArchivedItemProof is what a queued item's worktree proves about an archive
// its Item Branch already holds.
type ArchivedItemProof struct {
	Archived      bool   // the head holds a proven archive of the Spec
	ArchiveCommit string // the commit that removed the Spec's _prd.md
	Head          string // the item worktree head
	Refusal       string // non-empty: the cause the item cannot be proven
}

type ArchivedItemProver interface {
	ProveArchivedItem(ctx context.Context, workDir, specSlug string) (ArchivedItemProof, error)
}

type ItemRevalidator interface {
	// priorMerges is non-nil at item start and nil when a retry repeats only
	// the strict check. Owner evidence is collected only at item start.
	Revalidate(ctx context.Context, workDir, specSlug string, priorMerges []string) (Revalidation, error)
}

type VerificationRerunResult struct {
	Passed      bool
	Environment bool
}

type ItemRecovery interface {
	VerificationRerunCandidate(ctx context.Context, runID string) (string, error)
	RerunTaskVerification(ctx context.Context, runID, taskID string) (VerificationRerunResult, error)
	InspectItem(ctx context.Context, workDir, specSlug string) (ItemState, error)
	CarryForward(ctx context.Context, workDir, specSlug, branch, runID string) (CarryForwardResult, error)
}

type ItemHistory interface {
	Descends(ctx context.Context, workDir, ancestor, head string) (bool, error)
	RunStart(ctx context.Context, gitRoot, runID string) (string, error)
}

type ReviewCorrection struct {
	Accepted bool
	Reason   string
}

type ReviewCorrectionProver interface {
	ProveReviewCorrection(ctx context.Context, workDir string, archivedSpecs []string, candidate, head string) (ReviewCorrection, error)
}

// SecretRewrite proves that a rewritten candidate changes only Secret Match lines.
type SecretRewrite struct {
	Accepted bool
	Reason   string
}

type SecretRewriteProver interface {
	ProveSecretRewrite(ctx context.Context, workDir, base, candidate, head string, named []string) (SecretRewrite, error)
}

// MergeObservation records evidence that a parked item has already merged.
type MergeObservation struct {
	Merged         bool
	MergeCommit    string
	Head           string
	Evidence       string
	ClosedUnmerged bool
}

type MergeObserver interface {
	ObserveMerge(ctx context.Context, gitRoot string, item store.DeliveryQueueItem) (MergeObservation, error)
}

type RetryResult struct {
	Merge         MergeObservation
	SpecSlug      string
	Blocker       string
	Stage         store.DeliveryStage
	CarriedFrom   CarryForwardResult
	OwnerPID      int
	OwnerIdentity string
}

// WaitRunSlot marks blocker text persisted for status readers during a bounded wait.
const WaitRunSlot = "run-slot-wait"

type RunSlotHolder struct{ RunID, Repository, SpecSlug string }

type RunSlots struct {
	MaxActive int
	Holders   []RunSlotHolder
}

func (slots RunSlots) Free() bool {
	return slots.MaxActive == 0 || len(slots.Holders) < slots.MaxActive
}

// RunSlotRefusal preserves the Implement failure used by the no-wait park path.
type RunSlotRefusal struct {
	Slots RunSlots
	Err   error
}

func (refusal *RunSlotRefusal) Error() string { return refusal.Err.Error() }
func (refusal *RunSlotRefusal) Unwrap() error { return refusal.Err }

type RunSlotReader interface {
	RunSlots(context.Context) (RunSlots, error)
}

func RunSlotWaitText(deadline time.Time, slots RunSlots) string {
	text := fmt.Sprintf("%s: until %s; %d Run(s) hold %d slot(s)", WaitRunSlot, deadline.UTC().Format(time.RFC3339), len(slots.Holders), slots.MaxActive)
	holders := make([]string, 0, len(slots.Holders))
	for _, holder := range slots.Holders {
		holders = append(holders, fmt.Sprintf("%s in %s for %s", holder.RunID, holder.Repository, holder.SpecSlug))
	}
	if len(holders) > 0 {
		text += ": " + strings.Join(holders, ", ")
	}
	return text
}

type CandidateRunner interface {
	RunSpec(ctx context.Context, gitRoot, specSlug string) (RunResult, error)
}

type ItemWorkspace interface {
	CreateItemBranch(ctx context.Context, gitRoot, specSlug string) (branch, worktree string, err error)
	UseItemBranch(ctx context.Context, gitRoot, specSlug, branch, worktree string, provisioned bool) (string, error)
	ReleaseMergedRuns(ctx context.Context, gitRoot string, item store.DeliveryQueueItem) error
	RemoveItemBranch(ctx context.Context, gitRoot, branch, worktree string) error
}

type PrePRReviewer interface {
	ReviewPolicy(ctx context.Context, gitRoot, specSlug string) (ReviewPolicy, error)
	Review(ctx context.Context, gitRoot, specSlug, head string) (ReviewResult, error)
	RecordReviewOmission(ctx context.Context, gitRoot, specSlug, head string) error
}

type CandidateArchiver interface {
	Archive(ctx context.Context, gitRoot, specSlug, reviewedHead string) (ArchiveResult, error)
}

type PullRequestRecorder interface {
	RecordPullRequest(ctx context.Context, workDir, specSlug, head, number string) (PullRequestRecord, error)
}

type PullRequestRecord struct {
	Head  string
	Exact bool
}

type RepositoryGate interface {
	Gate(ctx context.Context, gitRoot, specSlug, head string) (GateResult, error)
}

type AuthorizationReader interface {
	Authorization(ctx context.Context, gitRoot, specSlug string) (Authorization, error)
}

type PublicationPlanner interface {
	Publication(ctx context.Context, gitRoot, specSlug, branch string) (Publication, error)
}

type Clock interface {
	Now() time.Time
}

type Sleeper interface {
	Sleep(context.Context, time.Duration) error
}

type PrerequisiteReader interface {
	UnmetPrerequisites(ctx context.Context, gitRoot, specSlug string) ([]string, error)
}

type ConflictResolver interface {
	ResolveConflict(ctx context.Context, workDir, specSlug, head string) (ConflictResolution, error)
}

type ConflictResolution struct {
	Head                     string
	SourcePaths, Regenerated []string
}

type FreeSpaceChecker interface {
	// LowFreeSpace names each inspected location below the Free-Space Floor,
	// as "<label> <path> has <N> MiB free, below 10240 MiB".
	LowFreeSpace(ctx context.Context) []string
}

// CorrectionSignGate records the candidate signs and checks their declarations.
type CorrectionSignGate interface {
	CheckCorrectionSigns(ctx context.Context, gitRoot, workDir, specSlug, head string) (CorrectionSignCheck, error)
}

type CorrectionSignCheck struct {
	Required   bool
	Undeclared []string
}

type EngineDependencies struct {
	CorrectionSigns  CorrectionSignGate
	TurnRecorder     TurnRecorder
	ReviewCapacity   int
	TurnPollInterval time.Duration

	Merges         MergeObserver
	Corrections    ReviewCorrectionProver
	SecretRewrites SecretRewriteProver
	Conflicts      ConflictResolver
	Prerequisites  PrerequisiteReader
	Workspace      ItemWorkspace
	Runner         CandidateRunner
	Reviewer       PrePRReviewer
	Recorder       PullRequestRecorder
	Archiver       CandidateArchiver
	FreeSpace      FreeSpaceChecker
	Gate           RepositoryGate
	Authorizer     AuthorizationReader
	Publication    PublicationPlanner
	PullRequests   PullRequestBoundary
	Recovery       ItemRecovery
	History        ItemHistory
	ArchivedItems  ArchivedItemProver
	Revalidator    ItemRevalidator
	Checks         CheckRecovery
	Log            io.Writer
	Clock          Clock
	Sleeper        Sleeper
	CheckTimeout   time.Duration
	CheckInterval  time.Duration

	RunSlots            RunSlotReader
	RunSlotWait         time.Duration
	RunSlotPollInterval time.Duration
}

type Engine struct {
	correctionSigns   CorrectionSignGate
	turnRecorder      TurnRecorder
	turnMu            sync.Mutex
	advancing         string
	prerequisiteWaits map[string][]string
	checkWaits        map[string][]string
	reviewCapacity    int
	turnPollInterval  time.Duration
	reviewSlots       *reviewSlots
	queuedTurnHeld    bool
	prerequisiteWait  bool

	merges         MergeObserver
	policyRefusals map[string]bool
	baseUpdates    map[string]int

	corrections    ReviewCorrectionProver
	secretRewrites SecretRewriteProver
	conflicts      ConflictResolver
	prerequisites  PrerequisiteReader
	store          *store.Store
	workspace      ItemWorkspace
	freeSpace      FreeSpaceChecker
	runner         CandidateRunner
	reviewer       PrePRReviewer
	recorder       PullRequestRecorder
	archiver       CandidateArchiver
	gate           RepositoryGate
	authorizer     AuthorizationReader
	publication    PublicationPlanner
	pullRequests   PullRequestBoundary
	recovery       ItemRecovery
	history        ItemHistory
	archivedItems  ArchivedItemProver
	revalidator    ItemRevalidator
	checks         CheckRecovery
	log            io.Writer
	clock          Clock
	sleeper        Sleeper
	checkTimeout   time.Duration
	checkInterval  time.Duration

	runSlots            RunSlotReader
	runSlotWait         time.Duration
	runSlotPollInterval time.Duration
}

type EngineResult struct {
	Items []store.DeliveryQueueItem
}

func NewEngine(runStore *store.Store, dependencies EngineDependencies) *Engine {
	log := dependencies.Log
	if log == nil {
		log = io.Discard
	}
	clock := dependencies.Clock
	if clock == nil {
		clock = realClock{}
	}
	sleeper := dependencies.Sleeper
	if sleeper == nil {
		sleeper = realSleeper{}
	}
	checkTimeout := dependencies.CheckTimeout
	if checkTimeout <= 0 {
		checkTimeout = defaultCheckTimeout
	}
	checkInterval := dependencies.CheckInterval
	if checkInterval <= 0 {
		checkInterval = defaultCheckInterval
	}
	runSlotPollInterval := dependencies.RunSlotPollInterval
	if runSlotPollInterval <= 0 {
		runSlotPollInterval = 30 * time.Second
	}
	reviewCapacity := max(1, dependencies.ReviewCapacity)
	turnPollInterval := dependencies.TurnPollInterval
	if turnPollInterval <= 0 {
		turnPollInterval = defaultTurnPollInterval
	}
	return &Engine{
		correctionSigns:  dependencies.CorrectionSigns,
		turnRecorder:     dependencies.TurnRecorder,
		reviewCapacity:   reviewCapacity,
		turnPollInterval: turnPollInterval,

		merges:         dependencies.Merges,
		corrections:    dependencies.Corrections,
		secretRewrites: dependencies.SecretRewrites,
		conflicts:      dependencies.Conflicts,
		store:          runStore,
		prerequisites:  dependencies.Prerequisites,
		workspace:      dependencies.Workspace,
		freeSpace:      dependencies.FreeSpace,
		runner:         dependencies.Runner,
		reviewer:       dependencies.Reviewer,
		recorder:       dependencies.Recorder,
		archiver:       dependencies.Archiver,
		gate:           dependencies.Gate,
		authorizer:     dependencies.Authorizer,
		publication:    dependencies.Publication,
		pullRequests:   dependencies.PullRequests,
		recovery:       dependencies.Recovery,
		history:        dependencies.History,
		archivedItems:  dependencies.ArchivedItems,
		revalidator:    dependencies.Revalidator,
		checks:         dependencies.Checks,
		log:            log,
		clock:          clock,
		sleeper:        sleeper,
		checkTimeout:   checkTimeout,
		checkInterval:  checkInterval,

		runSlots:            dependencies.RunSlots,
		runSlotWait:         dependencies.RunSlotWait,
		runSlotPollInterval: runSlotPollInterval,
	}
}

func (engine *Engine) Retry(ctx context.Context, gitRoot, specSlug string) (RetryResult, error) {
	validationErr := engine.validateRetry()
	if engine == nil || engine.store == nil {
		return RetryResult{}, validationErr
	}
	gitRoot = strings.TrimSpace(gitRoot)
	specSlug = strings.TrimSpace(specSlug)
	if gitRoot == "" {
		return RetryResult{}, errors.New("retry Delivery Queue item: Git root is required")
	}
	if specSlug == "" {
		return RetryResult{}, errors.New("retry Delivery Queue item: Spec slug is required")
	}

	queue, found, err := engine.store.DeliveryQueue(ctx, gitRoot)
	if err != nil {
		return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: read queue: %w", specSlug, err)
	}
	if !found {
		if validationErr != nil {
			return RetryResult{}, validationErr
		}
		return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: Delivery Queue for repository %q does not exist", specSlug, gitRoot)
	}
	var item store.DeliveryQueueItem
	itemFound := false
	for _, candidate := range queue.Items {
		if candidate.SpecSlug == specSlug {
			item = candidate
			itemFound = true
			break
		}
	}
	if !itemFound {
		return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: Delivery Queue does not contain the item", specSlug)
	}
	if engine.merges == nil && !prerequisitePark(item.Blocker) && !blockerMatches(item.Blocker, BlockerArchivedItemUnproven) && validationErr != nil {
		return RetryResult{}, validationErr
	}
	if item.Stage != store.DeliveryStageParked {
		return RetryResult{}, fmt.Errorf(
			"retry Delivery Queue item %q: item has stage %q and blocker %q; want stage %q",
			specSlug,
			item.Stage,
			item.Blocker,
			store.DeliveryStageParked,
		)
	}
	if engine.merges != nil {
		observation, err := engine.merges.ObserveMerge(ctx, gitRoot, item)
		if err == nil && observation.Merged && (strings.TrimSpace(observation.MergeCommit) == "" || strings.TrimSpace(observation.Head) == "") {
			err = errors.New("merged observation requires a merge commit and head")
		}
		if err != nil {
			return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: observe merge: %w", specSlug, err)
		}
		if observation.Merged {
			blocker := item.Blocker
			item.Stage = store.DeliveryStageMerged
			item.MergeCommit = observation.MergeCommit
			if len(item.CandidateCommits) == 0 || item.CandidateCommits[len(item.CandidateCommits)-1] != observation.Head {
				item.CandidateCommits = append(item.CandidateCommits, observation.Head)
			}
			pid, identity, err := engine.store.RecordDeliveryQueueItemMerged(ctx, gitRoot, item, blocker)
			if err != nil {
				return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: %w", specSlug, err)
			}
			return RetryResult{SpecSlug: specSlug, Blocker: blocker, Stage: item.Stage, Merge: observation, OwnerPID: pid, OwnerIdentity: identity}, nil
		}
		if observation.ClosedUnmerged {
			return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: pull request #%s was closed without merging; reopen it or merge the Spec into the default branch, then run roundfix deliver retry %s", specSlug, item.PullRequestNumber, specSlug)
		}
		if !prerequisitePark(item.Blocker) && !blockerMatches(item.Blocker, BlockerArchivedItemUnproven) && validationErr != nil {
			return RetryResult{}, validationErr
		}
	}
	if queue.Limits.MaxTokens > 0 {
		usage, err := engine.store.DeliveryQueueTokenUsage(ctx, gitRoot)
		if err != nil {
			return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: read queue token usage: %w", specSlug, err)
		}
		if usage.Total.Tokens != nil && *usage.Total.Tokens >= queue.Limits.MaxTokens {
			return RetryResult{}, fmt.Errorf(
				"retry Delivery Queue item %q: queue token ceiling %d was reached with %d tokens; start a new queue with roundfix deliver start",
				specSlug, queue.Limits.MaxTokens, *usage.Total.Tokens,
			)
		}
	}
	if item.Blocker == BlockerQueueDeadline {
		return RetryResult{}, fmt.Errorf(
			"retry Delivery Queue item %q: queue deadline %s was reached; start a new queue with roundfix deliver start",
			specSlug,
			queue.Limits.Deadline.UTC().Format(time.RFC3339),
		)
	}
	if !blockerMatches(item.Blocker, BlockerRuntimeInfrastructure) && !blockerMatches(item.Blocker, BlockerDiskFull) && queue.Limits.MaxRetries != 0 && item.RetryCount >= queue.Limits.MaxRetries {
		return RetryResult{}, fmt.Errorf(
			"retry Delivery Queue item %q: retry count %d reached queue limit %d: %w",
			specSlug,
			item.RetryCount,
			queue.Limits.MaxRetries,
			store.ErrDeliveryRetryLimit,
		)
	}

	// An item parked before it has an Item Branch never started; the owner
	// creates its branch as on a first start.
	if blockerMatches(item.Blocker, BlockerArchivedItemUnproven) || prerequisitePark(item.Blocker) || strings.TrimSpace(item.Branch) == "" {
		blocker := item.Blocker
		item.Stage = store.DeliveryStageQueued
		pid, identity, err := engine.store.RetryDeliveryQueueItem(ctx, gitRoot, item, blocker)
		if err != nil {
			return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: %w", specSlug, err)
		}
		return RetryResult{SpecSlug: specSlug, Blocker: blocker, Stage: item.Stage, OwnerPID: pid, OwnerIdentity: identity}, nil
	}

	workDir, err := engine.workspace.UseItemBranch(
		ctx,
		gitRoot,
		item.SpecSlug,
		item.Branch,
		item.Worktree,
		item.WorktreeProvisioned,
	)
	if err != nil {
		if errors.Is(err, ErrItemWorktreeMissing) {
			return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: item branch %q is missing: %w", specSlug, item.Branch, err)
		}
		return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: use item branch %q: %w", specSlug, item.Branch, err)
	}
	workDir = strings.TrimSpace(workDir)
	if workDir == "" {
		return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: item worktree is empty", specSlug)
	}

	state, err := engine.recovery.InspectItem(ctx, workDir, item.SpecSlug)
	if err != nil {
		return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: inspect item: %w", specSlug, err)
	}
	result := RetryResult{SpecSlug: item.SpecSlug, Blocker: item.Blocker}
	correctivePrefix := BlockerCorrectiveSpecRequired + ":"
	if strings.HasPrefix(item.Blocker, correctivePrefix) {
		archivedSpecs := strings.TrimSpace(strings.TrimPrefix(item.Blocker, correctivePrefix))
		candidate, err := candidateHead(item)
		if err != nil {
			return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: %w", specSlug, err)
		}
		head := strings.TrimSpace(state.Head)
		if head != candidate {
			proof := ReviewCorrection{}
			suffix := ""
			if engine.corrections != nil && head != "" {
				slugs := strings.Split(archivedSpecs, ",")
				for index := range slugs {
					slugs[index] = strings.TrimSpace(slugs[index])
				}
				proof, err = engine.corrections.ProveReviewCorrection(ctx, workDir, slugs, candidate, head)
				if err != nil {
					fmt.Fprintf(engine.log, "roundfix: review correction proof: Delivery Queue item %s: %v\n", specSlug, err)
					proof = ReviewCorrection{Reason: err.Error()}
				}
				suffix = " (" + proof.Reason + ")"
			}
			if !proof.Accepted {
				return RetryResult{}, fmt.Errorf(
					"retry Delivery Queue item %q: archived Specs %s were reviewed at parked candidate head %q, but the item head is %q%s; author a corrective Spec with its own authorization and QA gate",
					specSlug, archivedSpecs, candidate, head, suffix,
				)
			}
			item.CandidateCommits = append(item.CandidateCommits, head)
		}
		item.Stage = store.DeliveryStageReviewing
	} else if blockerMatches(item.Blocker, BlockerPullRequestConflict) {
		candidate, err := candidateHead(item)
		if err != nil {
			return RetryResult{}, fmt.Errorf("retry conflict candidate: %w", err)
		}
		head := strings.TrimSpace(state.Head)
		if head != candidate {
			if engine.history == nil {
				return RetryResult{}, errors.New("retry conflict: item history is required for a moved head")
			}
			accepted, err := engine.history.Descends(ctx, workDir, candidate, head)
			if err != nil {
				return RetryResult{}, fmt.Errorf("prove resolved conflict ancestry: %w", err)
			}
			if head == "" || !accepted {
				return RetryResult{}, fmt.Errorf("retry conflict: item head %q does not descend from candidate %q", head, candidate)
			}
			item.CandidateCommits = append(item.CandidateCommits, head)
		}
		item.Stage = store.DeliveryStageReviewing
	} else if state.Archived {
		candidate, candidateErr := candidateHead(item)
		operatorArchive := state.QAOverride
		if candidateErr != nil && !operatorArchive {
			return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: %w", specSlug, candidateErr)
		}
		head := strings.TrimSpace(state.Head)
		accepted := false
		if head != candidate && engine.history != nil && (item.Blocker != BlockerQAEnvironmentPartial || state.QAOverride) {
			anchor := candidate
			if len(item.CandidateCommits) == 0 {
				anchor, err = engine.history.RunStart(ctx, gitRoot, item.RunID)
			}
			anchor = strings.TrimSpace(anchor)
			if err == nil && anchor != "" && head != "" {
				accepted, err = engine.history.Descends(ctx, workDir, anchor, head)
			}
			if err != nil {
				accepted = false
				fmt.Fprintf(engine.log, "roundfix: archived retry proof: Delivery Queue item %s: %v\n", specSlug, err)
			}
		}
		rewriteReason := ""
		if head != candidate && !accepted && candidateErr == nil && head != "" &&
			blockerMatches(item.Blocker, BlockerSecretFound) && engine.secretRewrites != nil {
			rewriteReason = "the item has no Run start to bound the rewrite"
			if engine.history != nil {
				base, baseErr := engine.history.RunStart(ctx, gitRoot, item.RunID)
				base = strings.TrimSpace(base)
				if baseErr == nil && base != "" {
					proof, proofErr := engine.secretRewrites.ProveSecretRewrite(ctx, workDir, base, candidate, head, secretRewritePaths(item.Blocker))
					accepted, rewriteReason = proof.Accepted, proof.Reason
					if proofErr != nil {
						accepted, rewriteReason = false, proofErr.Error()
					}
				}
			}
		}
		if (head != candidate || candidateErr != nil) && !accepted {
			reason := fmt.Sprintf("retry Delivery Queue item %q: archived item head %q differs from candidate head %q", specSlug, head, candidate)
			if rewriteReason != "" {
				reason += " (" + rewriteReason + ")"
			}
			return RetryResult{}, errors.New(reason)
		}
		if accepted {
			item.CandidateCommits = append(item.CandidateCommits, head)
			item.Stage = store.DeliveryStageReviewing
		} else if strings.TrimSpace(item.PullRequestNumber) == "" {
			item.Stage = store.DeliveryStageGating
		} else {
			item.Stage = store.DeliveryStageChecking
		}
	} else {
		if strings.TrimSpace(item.RunID) == "" {
			revalidation, err := engine.revalidator.Revalidate(ctx, workDir, item.SpecSlug, nil)
			if err != nil {
				return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: revalidate item: %w", specSlug, err)
			}
			if len(revalidation.Findings) > 0 {
				return RetryResult{}, fmt.Errorf(
					"retry Delivery Queue item %q: revalidation failed: %s",
					specSlug,
					strings.Join(revalidation.Findings, ", "),
				)
			}
			if len(revalidation.NumberedFiles.Collisions) > 0 {
				return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: numbered file collision: %s", specSlug, revalidation.NumberedFiles.Detail())
			}
		}
		carried, err := engine.recovery.CarryForward(
			ctx,
			workDir,
			item.SpecSlug,
			item.Branch,
			item.RunID,
		)
		if err != nil {
			return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: carry forward: %w", specSlug, err)
		}
		carried.RunID = strings.TrimSpace(carried.RunID)
		item.RunID = carried.RunID
		result.CarriedFrom = carried

		state, err = engine.recovery.InspectItem(ctx, workDir, item.SpecSlug)
		if err != nil {
			return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: inspect item after carry-forward: %w", specSlug, err)
		}
		if len(state.UnfinishedTasks) > 0 {
			item.Stage = store.DeliveryStageRunning
		} else {
			head := strings.TrimSpace(state.Head)
			if head == "" {
				return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: current item head is empty", specSlug)
			}
			if len(item.CandidateCommits) == 0 || strings.TrimSpace(item.CandidateCommits[len(item.CandidateCommits)-1]) != head {
				item.CandidateCommits = append(item.CandidateCommits, head)
			}
			item.Stage = store.DeliveryStageReviewing
		}
	}

	ownerPID, ownerIdentity, err := engine.store.RetryDeliveryQueueItem(ctx, gitRoot, item, result.Blocker)
	if err != nil {
		return RetryResult{}, fmt.Errorf("retry Delivery Queue item %q: %w", specSlug, err)
	}
	result.Stage = item.Stage
	result.OwnerPID = ownerPID
	result.OwnerIdentity = ownerIdentity
	return result, nil
}

func (engine *Engine) validateRetry() error {
	switch {
	case engine == nil:
		return errors.New("retry Delivery Queue item: engine is required")
	case engine.store == nil:
		return errors.New("retry Delivery Queue item: store is required")
	case engine.workspace == nil:
		return errors.New("retry Delivery Queue item: item workspace is required")
	case engine.recovery == nil:
		return errors.New("retry Delivery Queue item: item recovery is required")
	case engine.revalidator == nil:
		return errors.New("retry Delivery Queue item: item revalidator is required")
	default:
		return nil
	}
}

func (engine *Engine) Run(ctx context.Context, gitRoot string) (EngineResult, error) {
	if err := engine.validate(); err != nil {
		return EngineResult{}, err
	}
	gitRoot = strings.TrimSpace(gitRoot)
	if gitRoot == "" {
		return EngineResult{}, errors.New("run Delivery Engine: Git root is required")
	}
	queue, found, err := engine.store.DeliveryQueue(ctx, gitRoot)
	if err != nil {
		return EngineResult{}, fmt.Errorf("run Delivery Engine: read queue: %w", err)
	}
	if !found {
		return EngineResult{}, fmt.Errorf("run Delivery Engine: Delivery Queue for repository %q does not exist", gitRoot)
	}

	slots := newReviewSlots(engine, gitRoot)
	engine.reviewSlots = slots
	engine.advancing = ""
	engine.prerequisiteWaits = make(map[string][]string)
	engine.checkWaits = make(map[string][]string)
	slots.start(ctx)
	defer func() {
		slots.stop()
		engine.reviewSlots = nil
	}()
	firstPass := true
	// Preserve prerequisite waits and releases for the next Run call, as
	// before: internal passes exist only to drain this Run's review slots.
	deferredPrerequisites := make(map[string]bool)
	for {
		busyAtStart, _, generation, slotErr := slots.snapshot()
		if slotErr != nil {
			return EngineResult{}, slotErr
		}
		if err := engine.releasePrerequisites(ctx, gitRoot, &queue); err != nil {
			return EngineResult{}, err
		}
		engine.queuedTurnHeld = false
		for index := range queue.Items {
			if err := ctx.Err(); err != nil {
				return EngineResult{}, fmt.Errorf("run Delivery Engine: %w", err)
			}
			item := queue.Items[index]
			if deferredPrerequisites[item.SpecSlug] && (item.Stage == store.DeliveryStageQueued || item.Stage == store.DeliveryStageParked) {
				continue
			}
			item, resumed, held := slots.claimForPass(item)
			if held {
				continue
			}
			if !resumed && item.Stage == store.DeliveryStageReviewing {
				// A review may have ended after this pass read its queue.
				fresh, _, err := engine.store.DeliveryQueue(ctx, gitRoot)
				if err != nil {
					return EngineResult{}, fmt.Errorf("read claimed review: %w", err)
				}
				for _, candidate := range fresh.Items {
					if candidate.SpecSlug == item.SpecSlug {
						item = candidate
					}
				}
				if item.Stage != store.DeliveryStageReviewing {
					slots.release(item.SpecSlug)
				}
			}
			if !firstPass && !resumed && item.Stage == store.DeliveryStageMerged {
				continue
			}
			if item.Stage == store.DeliveryStageParked {
				deferredPrerequisites[item.SpecSlug] = prerequisitePark(item.Blocker)
				continue
			}
			if item.Stage == store.DeliveryStageQueued &&
				!queue.Limits.Deadline.IsZero() &&
				!engine.clock.Now().Before(queue.Limits.Deadline) {
				if err := engine.park(ctx, gitRoot, &item, BlockerQueueDeadline); err != nil {
					return EngineResult{}, fmt.Errorf("park Spec %q at queue deadline: %w", item.SpecSlug, err)
				}
				queue.Items[index] = item
				continue
			}
			if item.Stage == store.DeliveryStageQueued && queue.Limits.MaxTokens > 0 {
				usage, err := engine.store.DeliveryQueueTokenUsage(ctx, gitRoot)
				if err != nil {
					return EngineResult{}, fmt.Errorf("start Spec %q: read queue token usage: %w", item.SpecSlug, err)
				}
				if usage.Total.Tokens != nil && *usage.Total.Tokens >= queue.Limits.MaxTokens {
					if err := engine.park(ctx, gitRoot, &item, BlockerQueueTokenCeiling); err != nil {
						return EngineResult{}, fmt.Errorf("park Spec %q at queue token ceiling: %w", item.SpecSlug, err)
					}
					queue.Items[index] = item
					continue
				}
			}
			if item.Stage != store.DeliveryStageMerged {
				priorMerges := mergedCommitsBefore(queue.Items, index)
				engine.prerequisiteWait = false
				engine.advancingTurn(ctx, gitRoot, item.SpecSlug)
				var advanceErr error
				if resumed {
					advanceErr = engine.advanceStages(ctx, gitRoot, &item)
				} else {
					advanceErr = engine.advanceItem(ctx, gitRoot, &item, priorMerges)
				}
				engine.advancingTurn(ctx, gitRoot, "")
				if engine.prerequisiteWait {
					deferredPrerequisites[item.SpecSlug] = true
				}
				if err := advanceErr; err != nil {
					if ctx.Err() != nil {
						return EngineResult{}, fmt.Errorf("deliver Spec %q: %w", item.SpecSlug, err)
					}
					reason := stepErrorBlocker(err)
					if parkErr := engine.park(ctx, gitRoot, &item, reason); parkErr != nil {
						return EngineResult{}, fmt.Errorf("deliver Spec %q: %w", item.SpecSlug, errors.Join(err, parkErr))
					}
				}
			}
			if item.Stage != store.DeliveryStageReviewing {
				slots.release(item.SpecSlug)
			}
			if item.Stage == store.DeliveryStageMerged {
				releaseErr := engine.workspace.ReleaseMergedRuns(ctx, gitRoot, item)
				removeErr := engine.workspace.RemoveItemBranch(ctx, gitRoot, item.Branch, item.Worktree)
				if cleanupErr := errors.Join(releaseErr, removeErr); cleanupErr != nil {
					item.Blocker = cleanupWarningPrefix + ": " + cleanupErr.Error()
					if persistErr := engine.store.UpdateDeliveryQueueItem(ctx, gitRoot, item); persistErr != nil {
						return EngineResult{}, fmt.Errorf(
							"record cleanup warning for merged Spec %q after %v: %w",
							item.SpecSlug,
							cleanupErr,
							persistErr,
						)
					}
				} else if strings.HasPrefix(item.Blocker, cleanupWarningPrefix) {
					item.Blocker = ""
					if err := engine.store.UpdateDeliveryQueueItem(ctx, gitRoot, item); err != nil {
						return EngineResult{}, fmt.Errorf("clear cleanup warning for merged Spec %q: %w", item.SpecSlug, err)
					}
				}
			}
			queue.Items[index] = item
			if item.Stage == store.DeliveryStageMerged {
				if err := engine.releasePrerequisites(ctx, gitRoot, &queue); err != nil {
					return EngineResult{}, err
				}
			}
		}
		busy, returned, after, slotErr := slots.snapshot()
		if slotErr != nil {
			return EngineResult{}, slotErr
		}
		if err := ctx.Err(); err != nil {
			return EngineResult{}, fmt.Errorf("run Delivery Engine: %w", err)
		}
		if !busyAtStart && !busy && !returned && generation == after {
			fresh, _, err := engine.store.DeliveryQueue(ctx, gitRoot)
			if err != nil {
				return EngineResult{}, fmt.Errorf("read final Delivery Queue: %w", err)
			}
			return EngineResult{Items: fresh.Items}, nil
		}
		if busy && !returned {
			select {
			case <-ctx.Done():
				return EngineResult{}, fmt.Errorf("run Delivery Engine: %w", ctx.Err())
			case <-slots.changed:
			}
		}
		queue, _, err = engine.store.DeliveryQueue(ctx, gitRoot)
		if err != nil {
			return EngineResult{}, fmt.Errorf("read Delivery Queue pass: %w", err)
		}
		firstPass = false
	}
}

// reviewSlotsChanged is the single engine boundary for slot and poll events.
func (engine *Engine) reviewSlotsChanged() {
	engine.recordTurn(engine.reviewSlots.ctx, engine.reviewSlots.gitRoot)
	select {
	case engine.reviewSlots.changed <- struct{}{}:
	default:
	}
}

func (engine *Engine) validate() error {
	switch {
	case engine == nil:
		return errors.New("run Delivery Engine: engine is required")
	case engine.store == nil:
		return errors.New("run Delivery Engine: store is required")
	case engine.workspace == nil:
		return errors.New("run Delivery Engine: item workspace is required")
	case engine.runner == nil:
		return errors.New("run Delivery Engine: candidate runner is required")
	case engine.reviewer == nil:
		return errors.New("run Delivery Engine: reviewer is required")
	case engine.archiver == nil:
		return errors.New("run Delivery Engine: archiver is required")
	case engine.gate == nil:
		return errors.New("run Delivery Engine: repository gate is required")
	case engine.authorizer == nil:
		return errors.New("run Delivery Engine: authorization reader is required")
	case engine.publication == nil:
		return errors.New("run Delivery Engine: publication planner is required")
	case engine.pullRequests == nil:
		return errors.New("run Delivery Engine: pull request boundary is required")
	case engine.revalidator == nil:
		return errors.New("run Delivery Engine: item revalidator is required")
	default:
		return nil
	}
}

func (engine *Engine) advanceItem(
	ctx context.Context,
	gitRoot string,
	item *store.DeliveryQueueItem,
	priorMerges []string,
) error {
	if item.Stage == store.DeliveryStageQueued {
		if engine.prerequisites != nil {
			unmet, err := engine.prerequisites.UnmetPrerequisites(ctx, gitRoot, item.SpecSlug)
			if err != nil {
				return fmt.Errorf("read prerequisites: %w", err)
			}
			if len(unmet) > 0 {
				queue, _, err := engine.store.DeliveryQueue(ctx, gitRoot)
				if err != nil {
					return fmt.Errorf("read prerequisite queue: %w", err)
				}
				waiting := true
				for _, slug := range unmet {
					found := false
					for _, other := range queue.Items {
						if other.SpecSlug == slug && other.Stage != store.DeliveryStageParked && other.Stage != store.DeliveryStageMerged {
							found = true
							break
						}
					}
					waiting = waiting && found
				}
				if waiting {
					engine.prerequisiteWait = true
					engine.prerequisiteTurn(ctx, gitRoot, item.SpecSlug, unmet)
					fmt.Fprintf(engine.log, "roundfix: prerequisite wait: Delivery Queue item %s: %s\n", item.SpecSlug, strings.Join(unmet, ", "))
					return nil
				}
				return engine.park(ctx, gitRoot, item, BlockerPrerequisiteUnmerged+": "+strings.Join(unmet, ", "))
			}
		}
		queue, _, err := engine.store.DeliveryQueue(ctx, gitRoot)
		if err != nil {
			return fmt.Errorf("read queued start order: %w", err)
		}
		for _, earlier := range queue.Items {
			if earlier.Position >= item.Position {
				continue
			}
			switch earlier.Stage {
			case store.DeliveryStageRunning, store.DeliveryStageReviewing, store.DeliveryStageArchiving,
				store.DeliveryStageGating, store.DeliveryStagePublishing, store.DeliveryStageChecking, store.DeliveryStageMerging:
				engine.queuedTurnHeld = true
			}
		}
		if engine.queuedTurnHeld {
			return nil
		}
		branch, itemWorktree, err := engine.workspace.CreateItemBranch(ctx, gitRoot, item.SpecSlug)
		if err != nil {
			return fmt.Errorf("create item worktree: %w", err)
		}
		item.Branch = strings.TrimSpace(branch)
		if item.Branch == "" {
			return errors.New("create item worktree: branch is empty")
		}
		item.Worktree = strings.TrimSpace(itemWorktree)
		if item.Worktree == "" {
			return errors.New("create item worktree: path is empty")
		}
		item.WorktreeProvisioned = true
		if engine.archivedItems != nil {
			proof, err := engine.archivedItems.ProveArchivedItem(ctx, item.Worktree, item.SpecSlug)
			if err != nil {
				return fmt.Errorf("prove archived item: %w", err)
			}
			if proof.Refusal != "" {
				return engine.park(ctx, gitRoot, item, BlockerArchivedItemUnproven+": "+proof.Refusal)
			}
			if proof.Archived {
				if proof.Head == "" {
					return errors.New("prove archived item: archived item head is empty")
				}
				fmt.Fprintf(engine.log, "roundfix: Delivery Queue item %s: item branch %s already archives the Spec at %s; resuming at reviewing\n", item.SpecSlug, item.Branch, proof.ArchiveCommit)
				item.CandidateCommits = []string{proof.Head}
				if err := engine.setStage(ctx, gitRoot, item, store.DeliveryStageReviewing); err != nil {
					return err
				}
			}
		}
		if item.Stage == store.DeliveryStageQueued {
			revalidation, err := engine.revalidator.Revalidate(ctx, item.Worktree, item.SpecSlug, priorMerges)
			warnings := make([]string, 0, 2)
			if len(revalidation.ChangedPremises) > 0 {
				warnings = append(warnings, fmt.Sprintf(
					"%s: %s (merge %s)",
					WarningPremiseChanged,
					strings.Join(revalidation.ChangedPremises, ", "),
					strings.Join(revalidation.ChangedBy, ", "),
				))
			}
			if ownerWarning := strings.TrimSpace(revalidation.OwnerWarning); ownerWarning != "" {
				warnings = append(warnings, ownerWarning)
			}
			if len(warnings) > 0 {
				item.Warning = strings.Join(warnings, "; ")
				fmt.Fprintf(engine.log, "roundfix: warning: Delivery Queue item %s: %s\n", item.SpecSlug, item.Warning)
			}
			if err != nil {
				return fmt.Errorf("revalidate item: %w", err)
			}
			if len(revalidation.Findings) > 0 {
				return engine.park(
					ctx,
					gitRoot,
					item,
					BlockerRevalidationFailed+": "+strings.Join(revalidation.Findings, ", "),
				)
			}
			if len(revalidation.NumberedFiles.Collisions) > 0 {
				return engine.park(ctx, gitRoot, item, revalidation.NumberedFiles.Blocker())
			}
			if err := engine.setStage(ctx, gitRoot, item, store.DeliveryStageRunning); err != nil {
				return err
			}
		}
	} else {
		if strings.TrimSpace(item.Branch) == "" {
			return errors.New("recorded item branch is missing")
		}
		itemWorktree, err := engine.workspace.UseItemBranch(
			ctx,
			gitRoot,
			item.SpecSlug,
			item.Branch,
			item.Worktree,
			item.WorktreeProvisioned,
		)
		if err != nil {
			if errors.Is(err, ErrItemWorktreeMissing) {
				return engine.park(ctx, gitRoot, item, BlockerItemWorktreeMissing)
			}
			return fmt.Errorf("use item branch %q: %w", item.Branch, err)
		}
		item.Worktree = strings.TrimSpace(itemWorktree)
		if item.Worktree == "" {
			return errors.New("use item branch: worktree is empty")
		}
		item.WorktreeProvisioned = true
	}
	return engine.advanceStages(ctx, gitRoot, item)
}

func (engine *Engine) advanceStages(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem) error {
	for item.Stage != store.DeliveryStageMerged && item.Stage != store.DeliveryStageParked {
		switch item.Stage {
		case store.DeliveryStageRunning:
			if err := engine.runCandidate(ctx, gitRoot, item); err != nil {
				return err
			}
		case store.DeliveryStageReviewing:
			engine.reviewSlots.take(*item)
			return nil
		case store.DeliveryStageArchiving:
			if err := engine.archiveCandidate(ctx, gitRoot, item); err != nil {
				return err
			}
		case store.DeliveryStageGating:
			if err := engine.gateCandidate(ctx, gitRoot, item); err != nil {
				return err
			}
		case store.DeliveryStagePublishing:
			if err := engine.publishCandidate(ctx, gitRoot, item); err != nil {
				return err
			}
		case store.DeliveryStageChecking:
			if err := engine.checkCandidate(ctx, gitRoot, item); err != nil {
				return err
			}
		case store.DeliveryStageMerging:
			if err := engine.mergeCandidate(ctx, gitRoot, item); err != nil {
				return err
			}
		default:
			return fmt.Errorf("stage %q is not resumable", item.Stage)
		}
	}
	return nil
}

func mergedCommitsBefore(items []store.DeliveryQueueItem, index int) []string {
	commits := make([]string, 0, index)
	for _, item := range items[:index] {
		mergeCommit := strings.TrimSpace(item.MergeCommit)
		if item.Stage == store.DeliveryStageMerged && mergeCommit != "" {
			commits = append(commits, mergeCommit)
		}
	}
	return commits
}

func (engine *Engine) checkFreeSpace(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem, phase string) error {
	if engine.freeSpace == nil {
		return nil
	}
	locations := engine.freeSpace.LowFreeSpace(ctx)
	var segments []string
	for _, segment := range strings.Split(item.Warning, "; ") {
		if segment != "" && !strings.HasPrefix(segment, WarningLowDisk+":") {
			segments = append(segments, segment)
		}
	}
	if len(locations) != 0 {
		warning := WarningLowDisk + ": " + strings.Join(locations, ", ")
		segments = append(segments, warning)
		fmt.Fprintf(engine.log, "roundfix: warning: Delivery Queue item %s: %s before its %s; the queue continues\n", item.SpecSlug, warning, phase)
	}
	warning := strings.Join(segments, "; ")
	if warning != item.Warning {
		item.Warning = warning
		if err := engine.store.UpdateDeliveryQueueItem(ctx, gitRoot, *item); err != nil {
			return fmt.Errorf("record low-disk warning: %w", err)
		}
	}
	return nil
}

// recordRun preserves executor provenance even when the owner has stopped.
func (engine *Engine) recordRun(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem, runID string) error {
	runID = strings.TrimSpace(runID)
	if runID == "" || runID == item.RunID {
		return nil
	}
	item.RunID = runID
	if err := engine.store.UpdateDeliveryQueueItem(context.WithoutCancel(ctx), gitRoot, *item); err != nil {
		return fmt.Errorf("record Implement Run: %w", err)
	}
	return nil
}

func (engine *Engine) runCandidate(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem) error {
	if err := engine.checkFreeSpace(ctx, gitRoot, item, "Implement Run"); err != nil {
		return err
	}
	workDir, err := itemWorkDir(*item)
	if err != nil {
		return err
	}
	if engine.recovery != nil && item.RunID != "" {
		task, err := engine.recovery.VerificationRerunCandidate(ctx, item.RunID)
		if err != nil {
			return fmt.Errorf("find verification rerun candidate: %w", err)
		}
		if task != "" {
			item.Blocker = "verification-rerun: " + task
			if err := engine.store.UpdateDeliveryQueueItem(ctx, gitRoot, *item); err != nil {
				return err
			}
			result, err := engine.recovery.RerunTaskVerification(ctx, item.RunID, task)
			item.Blocker = ""
			if updateErr := engine.store.UpdateDeliveryQueueItem(context.WithoutCancel(ctx), gitRoot, *item); err != nil || updateErr != nil {
				return errors.Join(err, updateErr)
			}
			if result.Environment && !result.Passed {
				return engine.park(ctx, gitRoot, item, BlockerVerificationRerunEnvironment+": "+task)
			}
			if result.Passed {
				if _, err := engine.recovery.CarryForward(ctx, workDir, item.SpecSlug, item.Branch, item.RunID); err != nil {
					return fmt.Errorf("carry verification rerun forward: %w", err)
				}
				state, err := engine.recovery.InspectItem(ctx, workDir, item.SpecSlug)
				if err != nil {
					return err
				}
				if len(state.UnfinishedTasks) == 0 {
					if strings.TrimSpace(state.Head) == "" {
						return errors.New("verification rerun item head is empty")
					}
					item.CandidateCommits = append(item.CandidateCommits, state.Head)
					return engine.setStage(ctx, gitRoot, item, store.DeliveryStageReviewing)
				}
			}
		}
	}
	result, err := engine.runner.RunSpec(ctx, workDir, item.SpecSlug)
	if recordErr := engine.recordRun(ctx, gitRoot, item, result.RunID); recordErr != nil {
		return errors.Join(err, recordErr)
	}
	if err != nil && engine.runSlots != nil && engine.runSlotWait > 0 {
		var refusal *RunSlotRefusal
		if errors.As(err, &refusal) {
			result, err = engine.waitRunSlot(ctx, gitRoot, workDir, item, refusal)
			if err != nil {
				return err
			}
			if item.Stage == store.DeliveryStageParked {
				return nil
			}
		}
	}
	if err != nil {
		return fmt.Errorf("run Implement executor: %w", err)
	}
	switch result.Outcome {
	case RunOutcomeUnresolved:
		if result.RuntimeInfrastructure != "" {
			return engine.park(ctx, gitRoot, item, BlockerRuntimeInfrastructure+": "+result.RuntimeInfrastructure)
		}
		if result.QAEnvironmentPartial {
			return engine.park(ctx, gitRoot, item, BlockerQAEnvironmentPartial)
		}
		return engine.park(ctx, gitRoot, item, RunUnresolvedBlocker(result))
	case RunOutcomeBudgetExceeded:
		return engine.park(ctx, gitRoot, item, BlockerRunBudgetExceeded)
	case RunOutcomeClean:
		if len(result.CandidateCommits) == 0 || strings.TrimSpace(result.CandidateCommits[len(result.CandidateCommits)-1]) == "" {
			return errors.New("clean Run returned no candidate head")
		}
	default:
		return fmt.Errorf("Implement executor returned invalid outcome %q", result.Outcome)
	}
	item.CandidateCommits = append([]string(nil), result.CandidateCommits...)
	return engine.setStage(ctx, gitRoot, item, store.DeliveryStageReviewing)
}

// waitRunSlot uses only the Implement refusal, recorded queue limits and slot
// reader. Holder ids, repositories and Specs reach the Run Database blocker
// printed by deliver status; counts and the deadline reach the owner's log.
// A free-slot observation grants no capacity: only RunSpec retries admission,
// and store.CreateRun's transaction remains the ceiling authority.
func (engine *Engine) waitRunSlot(ctx context.Context, gitRoot, workDir string, item *store.DeliveryQueueItem, refusal *RunSlotRefusal) (_ RunResult, waitErr error) {
	// Clear on every error path, even when cancellation raced a store update.
	// The owner stopping must not leave status displaying a live wait.
	defer func() {
		if waitErr != nil {
			item.Blocker = ""
			waitErr = errors.Join(waitErr, engine.store.UpdateDeliveryQueueItem(context.WithoutCancel(ctx), gitRoot, *item))
		}
	}()
	deadline := engine.clock.Now().Add(engine.runSlotWait)
	queue, _, err := engine.store.DeliveryQueue(ctx, gitRoot)
	if err != nil {
		return RunResult{}, fmt.Errorf("read Run slot wait queue: %w", err)
	}
	queueDeadline := !queue.Limits.Deadline.IsZero() && queue.Limits.Deadline.Before(deadline)
	if queueDeadline {
		deadline = queue.Limits.Deadline
	}
	slots := refusal.Slots
	fmt.Fprintf(engine.log, "roundfix: Delivery Queue item %s: waiting for a Run slot until %s; %d Run(s) hold %d slot(s)\n", item.SpecSlug, deadline.UTC().Format(time.RFC3339), len(slots.Holders), slots.MaxActive)
	for engine.clock.Now().Before(deadline) {
		text := RunSlotWaitText(deadline, slots)
		if item.Blocker != text {
			item.Blocker = text
			if err := engine.store.UpdateDeliveryQueueItem(ctx, gitRoot, *item); err != nil {
				return RunResult{}, fmt.Errorf("record Run slot wait: %w", err)
			}
		}
		interval := min(engine.runSlotPollInterval, deadline.Sub(engine.clock.Now()))
		if err := engine.sleeper.Sleep(ctx, interval); err != nil {
			return RunResult{}, err
		}
		if !engine.clock.Now().Before(deadline) {
			break
		}
		slots, err = engine.runSlots.RunSlots(ctx)
		if err != nil {
			return RunResult{}, fmt.Errorf("wait for a Run slot: %w", err)
		}
		if !engine.clock.Now().Before(deadline) {
			break
		}
		if !slots.Free() {
			continue
		}
		item.Blocker = ""
		if err := engine.store.UpdateDeliveryQueueItem(ctx, gitRoot, *item); err != nil {
			return RunResult{}, fmt.Errorf("clear Run slot wait: %w", err)
		}
		fmt.Fprintf(engine.log, "roundfix: Delivery Queue item %s: a Run slot is free; starting the Implement Run\n", item.SpecSlug)
		result, runErr := engine.runner.RunSpec(ctx, workDir, item.SpecSlug)
		if recordErr := engine.recordRun(ctx, gitRoot, item, result.RunID); recordErr != nil {
			return RunResult{}, errors.Join(runErr, recordErr)
		}
		if runErr == nil {
			return result, nil
		}
		if !errors.As(runErr, &refusal) {
			return RunResult{}, fmt.Errorf("run Implement executor: %w", runErr)
		}
		slots = refusal.Slots
	}
	if queueDeadline {
		return RunResult{}, engine.park(ctx, gitRoot, item, BlockerQueueDeadline)
	}
	return RunResult{}, fmt.Errorf("run Implement executor: %w", refusal.Err)
}

func (engine *Engine) reviewCandidate(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem) error {
	workDir, err := itemWorkDir(*item)
	if err != nil {
		return err
	}
	head, err := candidateHead(*item)
	if err != nil {
		return err
	}
	policy, err := engine.reviewer.ReviewPolicy(ctx, workDir, item.SpecSlug)
	if err != nil {
		return fmt.Errorf("resolve Pre-PR Review Policy: %w", err)
	}
	switch policy {
	case ReviewPolicyNone:
		if err := engine.reviewer.RecordReviewOmission(ctx, workDir, item.SpecSlug, head); err != nil {
			return fmt.Errorf("record configured review omission: %w", err)
		}
	case ReviewPolicyEnabled:
		result, err := engine.reviewer.Review(ctx, workDir, item.SpecSlug, head)
		if err != nil {
			return fmt.Errorf("run pre-PR review: %w", err)
		}
		switch result.Outcome {
		case ReviewOutcomeFindings:
			if len(result.ArchivedSpecs) > 0 {
				archivedSpecs := slices.Clone(result.ArchivedSpecs)
				slices.Sort(archivedSpecs)
				return engine.park(
					ctx,
					gitRoot,
					item,
					BlockerCorrectiveSpecRequired+": "+strings.Join(archivedSpecs, ", "),
				)
			}
			return engine.park(ctx, gitRoot, item, BlockerReviewFindings)
		case ReviewOutcomeBlocked:
			blocker := BlockerReviewBlocked
			firstLine, _, _ := strings.Cut(result.Reason, "\n")
			if reason := strings.TrimSpace(firstLine); reason != "" {
				blocker += ": " + reason
			}
			return engine.park(ctx, gitRoot, item, blocker)
		case ReviewOutcomeReviewed:
			if strings.TrimSpace(result.Head) != head {
				return engine.park(ctx, gitRoot, item, BlockerReviewStale)
			}
		default:
			return fmt.Errorf("pre-PR review returned invalid outcome %q", result.Outcome)
		}
	default:
		return fmt.Errorf("Pre-PR Review Policy %q is invalid", policy)
	}
	return engine.setStage(ctx, gitRoot, item, store.DeliveryStageArchiving)
}

func (engine *Engine) archiveCandidate(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem) error {
	workDir, err := itemWorkDir(*item)
	if err != nil {
		return err
	}
	reviewedHead, err := candidateHead(*item)
	if err != nil {
		return err
	}
	result, err := engine.archiver.Archive(ctx, workDir, item.SpecSlug, reviewedHead)
	if err != nil {
		return fmt.Errorf("archive Spec: %w", err)
	}
	if result.AlreadyArchived && strings.TrimSpace(result.Head) == reviewedHead {
		return engine.setStage(ctx, gitRoot, item, store.DeliveryStageGating)
	}
	result.Parent = strings.TrimSpace(result.Parent)
	result.Head = strings.TrimSpace(result.Head)
	if result.Parent != reviewedHead || result.Head == "" || result.Head == reviewedHead || !result.ExactSpecMove {
		return engine.park(ctx, gitRoot, item, BlockerReviewStale)
	}
	item.CandidateCommits = append(item.CandidateCommits, result.Head)
	return engine.setStage(ctx, gitRoot, item, store.DeliveryStageGating)
}

func (engine *Engine) gateCandidate(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem) error {
	if err := engine.checkFreeSpace(ctx, gitRoot, item, "repository gate"); err != nil {
		return err
	}
	workDir, err := itemWorkDir(*item)
	if err != nil {
		return err
	}
	head, err := candidateHead(*item)
	if err != nil {
		return err
	}
	result, err := engine.gate.Gate(ctx, workDir, item.SpecSlug, head)
	if err != nil {
		return fmt.Errorf("run repository gate: %w", err)
	}
	if !result.Passed {
		blocker := result.Blocker
		if blocker == "" {
			blocker = BlockerGateFailed
		}
		return engine.park(ctx, gitRoot, item, blocker)
	}
	return engine.setStage(ctx, gitRoot, item, store.DeliveryStagePublishing)
}

func (engine *Engine) publishCandidate(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem) error {
	workDir, err := itemWorkDir(*item)
	if err != nil {
		return err
	}
	authorized, err := engine.authorized(ctx, workDir, item.SpecSlug)
	if err != nil {
		return err
	}
	if !authorized {
		return engine.park(ctx, gitRoot, item, BlockerUnauthorized)
	}
	publication, err := engine.publication.Publication(ctx, workDir, item.SpecSlug, item.Branch)
	if err != nil {
		return fmt.Errorf("plan publication: %w", err)
	}
	if err := validatePublication(publication); err != nil {
		return err
	}
	if publication.HeadBranch != item.Branch {
		return fmt.Errorf("plan publication: PR Head Branch %q does not match recorded item branch %q", publication.HeadBranch, item.Branch)
	}
	head, err := candidateHead(*item)
	if err != nil {
		return err
	}
	if err := engine.push(ctx, gitRoot, workDir, item, publication, head); err != nil {
		return err
	}
	if item.Stage == store.DeliveryStageParked {
		return nil
	}
	pullRequest, err := engine.createPullRequest(ctx, gitRoot, workDir, item.SpecSlug, publication, head)
	if err != nil {
		return err
	}
	item.PullRequestNumber = pullRequest.Number
	return engine.setStage(ctx, gitRoot, item, store.DeliveryStageChecking)
}

func (engine *Engine) push(ctx context.Context, gitRoot, workDir string, item *store.DeliveryQueueItem, publication Publication, expectedHead string) error {
	pullRequests := engine.pullRequests.WithWorkDir(workDir)
	intent, unmatched, err := engine.actionIntent(ctx, gitRoot, item.SpecSlug, store.DeliveryActionPush)
	if err != nil {
		return err
	}
	if unmatched {
		observed, found, err := pullRequests.RemoteBranchHead(ctx, publication.Remote, publication.HeadBranch)
		if err != nil {
			return fmt.Errorf("reconcile push intent: %w", err)
		}
		if found {
			if observed.SHA == expectedHead {
				return engine.recordReceipt(ctx, intent.ID, expectedHead)
			}
		}
	} else {
		intent, err = engine.store.RecordDeliveryActionIntent(ctx, gitRoot, item.SpecSlug, store.DeliveryActionPush)
		if err != nil {
			return fmt.Errorf("record push intent: %w", err)
		}
	}

	remoteHead, err := pullRequests.PushBranch(ctx, publication.Remote, publication.HeadBranch, expectedHead)
	if err != nil {
		var refusal *secretscan.MatchesError
		if errors.As(err, &refusal) {
			matches := make([]string, len(refusal.Matches))
			for index, match := range refusal.Matches {
				matches[index] = match.String()
			}
			return engine.park(ctx, gitRoot, item, BlockerSecretFound+": "+strings.Join(matches, ", "))
		}
		return fmt.Errorf("push candidate: %w", err)
	}
	if remoteHead.SHA != expectedHead {
		return fmt.Errorf("push candidate: remote head is %q, expected %q", remoteHead.SHA, expectedHead)
	}
	return engine.recordReceipt(ctx, intent.ID, remoteHead.SHA)
}

func (engine *Engine) createPullRequest(
	ctx context.Context,
	gitRoot string,
	workDir string,
	specSlug string,
	publication Publication,
	expectedHead string,
) (PullRequest, error) {
	pullRequests := engine.pullRequests.WithWorkDir(workDir)
	intent, unmatched, err := engine.actionIntent(ctx, gitRoot, specSlug, store.DeliveryActionCreatePullRequest)
	if err != nil {
		return PullRequest{}, err
	}
	if !unmatched {
		intent, err = engine.store.RecordDeliveryActionIntent(ctx, gitRoot, specSlug, store.DeliveryActionCreatePullRequest)
		if err != nil {
			return PullRequest{}, fmt.Errorf("record create-pull-request intent: %w", err)
		}
	}
	result, err := pullRequests.FindOrCreatePullRequest(ctx, PullRequestRequest{
		HeadBranch: publication.HeadBranch,
		BaseBranch: publication.BaseBranch,
		Title:      publication.Title,
		Body:       publication.Body,
	})
	if err != nil {
		return PullRequest{}, fmt.Errorf("find or create pull request: %w", err)
	}
	if strings.TrimSpace(result.PullRequest.Number) == "" {
		return PullRequest{}, errors.New("find or create pull request: pull request number is empty")
	}
	if result.PullRequest.HeadBranch != publication.HeadBranch {
		return PullRequest{}, fmt.Errorf(
			"find or create pull request: PR Head Branch is %q, expected recorded item branch %q",
			result.PullRequest.HeadBranch,
			publication.HeadBranch,
		)
	}
	queue, _, err := engine.store.DeliveryQueue(ctx, gitRoot)
	if err != nil {
		return PullRequest{}, fmt.Errorf("read candidate history: %w", err)
	}
	var commits []string
	for _, item := range queue.Items {
		if item.SpecSlug == specSlug {
			commits = item.CandidateCommits
		}
	}
	expectedNumber := result.PullRequest.Number
	deadline := engine.clock.Now().Add(engine.checkTimeout)
	for result.PullRequest.HeadSHA != expectedHead && !result.Created && slices.Contains(commits, result.PullRequest.HeadSHA) {
		remaining := deadline.Sub(engine.clock.Now())
		if remaining <= 0 {
			break
		}
		if err := engine.sleeper.Sleep(ctx, min(engine.checkInterval, remaining)); err != nil {
			return PullRequest{}, fmt.Errorf("wait for pull request head: %w", err)
		}
		result, err = pullRequests.FindOrCreatePullRequest(ctx, PullRequestRequest{HeadBranch: publication.HeadBranch, BaseBranch: publication.BaseBranch, Title: publication.Title, Body: publication.Body})
		if err != nil {
			return PullRequest{}, fmt.Errorf("re-read pull request head: %w", err)
		}
		if result.PullRequest.HeadBranch != publication.HeadBranch || result.PullRequest.Number != expectedNumber {
			return PullRequest{}, errors.New("re-read pull request: identity changed")
		}
	}
	if result.PullRequest.HeadSHA != expectedHead {
		return PullRequest{}, fmt.Errorf("find or create pull request: PR Head Branch is at %q, expected %q", result.PullRequest.HeadSHA, expectedHead)
	}
	ownedByAnotherItem, err := engine.pullRequestOwnedByAnotherItem(ctx, gitRoot, specSlug, result.PullRequest.Number)
	if err != nil {
		return PullRequest{}, err
	}
	if ownedByAnotherItem {
		return PullRequest{}, fmt.Errorf("find or create pull request: pull request %s is recorded by another Delivery Queue item", result.PullRequest.Number)
	}
	if err := engine.recordReceipt(ctx, intent.ID, result.PullRequest.Number); err != nil {
		return PullRequest{}, err
	}
	return result.PullRequest, nil
}

func (engine *Engine) checkCandidate(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem) error {
	defer engine.checkTurn(ctx, gitRoot, item.SpecSlug, nil)
	workDir, err := itemWorkDir(*item)
	if err != nil {
		return err
	}
	pullRequests := engine.pullRequests.WithWorkDir(workDir)
	head, err := candidateHead(*item)
	if err != nil {
		return err
	}
	if engine.recorder != nil {
		record, err := engine.recorder.RecordPullRequest(ctx, workDir, item.SpecSlug, head, item.PullRequestNumber)
		if err != nil {
			return fmt.Errorf("record pull request: %w", err)
		}
		record.Head = strings.TrimSpace(record.Head)
		if record.Head != "" {
			if !record.Exact || record.Head == head {
				return engine.park(ctx, gitRoot, item, BlockerReviewStale)
			}
			item.CandidateCommits = append(item.CandidateCommits, record.Head)
			fmt.Fprintf(engine.log, "roundfix: Delivery Queue item %s: recorded pull request %s in its Archive Record\n", item.SpecSlug, item.PullRequestNumber)
			return engine.setStage(ctx, gitRoot, item, store.DeliveryStagePublishing)
		}
	}
	deadline := engine.clock.Now().Add(engine.checkTimeout)
	rerunRuns := make(map[string]bool)
	stalePairs := make(map[[2]string]bool)
	staleRuns := make(map[string]bool)
	rerunAttempts := make(map[string]int)
	rerunChecks := make(map[string]bool)
	timeoutRestarted := false
	lastMergeState := ""
	lastReadError := ""
	var lastPending, lastWrittenPending []string
	awaitedMergeState := ""
	for {
		report, err := pullRequests.CurrentHeadChecks(ctx, item.PullRequestNumber)
		if err == nil {
			lastReadError = ""
			if report.HeadSHA != head {
				if earlierCandidate(*item, report.HeadSHA) {
					fmt.Fprintf(engine.log, "roundfix: Delivery Queue item %s: pull request #%s holds earlier candidate %s, not candidate %s; returning to gating to push it\n", item.SpecSlug, item.PullRequestNumber, report.HeadSHA, head)
					return engine.setStage(ctx, gitRoot, item, store.DeliveryStageGating)
				}
				return engine.park(ctx, gitRoot, item, BlockerReviewStale)
			}
			if report.MergeState != lastMergeState {
				fmt.Fprintf(engine.log, "roundfix: checks: Delivery Queue item %s: merge state %s\n", item.SpecSlug, report.MergeState)
				lastMergeState = report.MergeState
			}
			if report.Mergeable == "CONFLICTING" {
				fmt.Fprintf(engine.log, "roundfix: conflict: Delivery Queue item %s: candidate %s\n", item.SpecSlug, head)
				if engine.conflicts == nil {
					return engine.park(ctx, gitRoot, item, BlockerPullRequestConflict)
				}
				resolution, err := engine.conflicts.ResolveConflict(ctx, workDir, item.SpecSlug, head)
				if err != nil {
					return fmt.Errorf("resolve pull request conflict: %w", err)
				}
				if len(resolution.SourcePaths) > 0 {
					return engine.park(ctx, gitRoot, item, BlockerPullRequestConflict+": "+strings.Join(resolution.SourcePaths, ", "))
				}
				if resolution.Head == "" || resolution.Head == head {
					return engine.park(ctx, gitRoot, item, BlockerPullRequestConflict)
				}
				fmt.Fprintf(engine.log, "roundfix: derived merge: Delivery Queue item %s: %s\n", item.SpecSlug, strings.Join(resolution.Regenerated, ", "))
				item.CandidateCommits = append(item.CandidateCommits, resolution.Head)
				return engine.setStage(ctx, gitRoot, item, store.DeliveryStageGating)
			}
			if report.MergeState == "BEHIND" {
				if engine.conflicts == nil {
					return engine.park(ctx, gitRoot, item, fmt.Sprintf("%s: pull request #%s is behind its base branch", BlockerPullRequestBehind, item.PullRequestNumber))
				}
				if engine.baseUpdates[item.SpecSlug] >= BaseUpdateLimit {
					return engine.park(ctx, gitRoot, item, fmt.Sprintf("%s: pull request #%s is still behind its base branch after %d Base Updates", BlockerPullRequestBehind, item.PullRequestNumber, BaseUpdateLimit))
				}
				resolution, err := engine.conflicts.ResolveConflict(ctx, workDir, item.SpecSlug, head)
				if err != nil {
					return fmt.Errorf("bring pull request up to date: %w", err)
				}
				if len(resolution.SourcePaths) > 0 {
					return engine.park(ctx, gitRoot, item, BlockerPullRequestConflict+": "+strings.Join(resolution.SourcePaths, ", "))
				}
				if resolution.Head != "" && resolution.Head != head {
					if engine.baseUpdates == nil {
						engine.baseUpdates = make(map[string]int)
					}
					engine.baseUpdates[item.SpecSlug]++
					fmt.Fprintf(engine.log, "roundfix: base update: Delivery Queue item %s: pull request #%s was behind its base branch; merged the default branch at %s\n", item.SpecSlug, item.PullRequestNumber, resolution.Head)
					item.CandidateCommits = append(item.CandidateCommits, resolution.Head)
					return engine.setStage(ctx, gitRoot, item, store.DeliveryStageGating)
				}
			}
			pending := report.Mergeable == "UNKNOWN"
			for _, check := range report.Checks {
				switch strings.ToLower(strings.TrimSpace(check.Bucket)) {
				case "pass":
					key := check.Workflow + ":" + check.Name
					if rerunChecks[key] {
						warning := BlockerFlakyCheck + ": " + check.Name + " passed on re-run"
						if item.Warning == "" {
							item.Warning = warning
						} else {
							item.Warning += "; " + warning
						}
						if err := engine.store.UpdateDeliveryQueueItem(ctx, gitRoot, *item); err != nil {
							return fmt.Errorf("record check re-run warning: %w", err)
						}
						delete(rerunChecks, key)
					}
				case "skipping":
				case "fail":
					if engine.checks == nil {
						return engine.park(ctx, gitRoot, item, checksFailedBlocker(report))
					}
					remote := "origin"
					if engine.publication != nil {
						if publication, pubErr := engine.publication.Publication(ctx, workDir, item.SpecSlug, item.Branch); pubErr == nil && strings.TrimSpace(publication.Remote) != "" {
							remote = publication.Remote
						}
					}
					failure, inspectErr := engine.checks.InspectFailedCheck(ctx, workDir, remote, head, check)
					if inspectErr != nil {
						if ctx.Err() != nil {
							return fmt.Errorf("inspect failed check: %w", inspectErr)
						}
						fmt.Fprintf(engine.log, "roundfix: check recovery: Delivery Queue item %s: %s\n", item.SpecSlug, inspectErr)
						return engine.park(ctx, gitRoot, item, checksFailedBlocker(report))
					}
					if failure.Stale {
						if stalePairs[[2]string{failure.RunID, failure.DefaultTip}] {
							pending = true
							continue
						}
					} else {
						if attempt, reran := rerunAttempts[failure.RunID]; reran && failure.Attempt <= attempt {
							// GitHub can still report the attempt whose re-run is queued.
							pending = true
							continue
						}
						if rerunRuns[failure.RunID] {
							if failure.OutsideChange {
								return engine.park(ctx, gitRoot, item, BlockerFlakyCheck+": "+strings.Join(failure.Packages, ", "))
							}
							return engine.park(ctx, gitRoot, item, checksFailedBlocker(report))
						}
						if !failure.OutsideChange || (failure.Attempt != 1 && !staleRuns[failure.RunID]) || failure.RunID == "" {
							return engine.park(ctx, gitRoot, item, checksFailedBlocker(report))
						}
					}
					if err := engine.checks.RerunFailedCheck(ctx, workDir, failure); err != nil {
						if ctx.Err() != nil {
							return fmt.Errorf("re-run failed check: %w", err)
						}
						fmt.Fprintf(engine.log, "roundfix: check recovery: Delivery Queue item %s: %s\n", item.SpecSlug, err)
						return engine.park(ctx, gitRoot, item, checksFailedBlocker(report))
					}
					rerunAttempts[failure.RunID] = failure.Attempt
					if failure.Stale {
						stalePairs[[2]string{failure.RunID, failure.DefaultTip}] = true
						staleRuns[failure.RunID] = true
						fmt.Fprintf(engine.log, "roundfix: check stale: Delivery Queue item %s: %s tested %s, default branch is at %s; re-run (run %s)\n", item.SpecSlug, check.Name, failure.TestedBase, failure.DefaultTip, failure.RunID)
					} else {
						rerunRuns[failure.RunID] = true
						for _, failed := range report.Checks {
							if failed.Bucket == "fail" && checkRunID(failed.Link) == failure.RunID {
								rerunChecks[failed.Workflow+":"+failed.Name] = true
							}
						}
						rerunChecks[check.Workflow+":"+check.Name] = true
						fmt.Fprintf(engine.log, "roundfix: check re-run: Delivery Queue item %s: %s (run %s)\n", item.SpecSlug, check.Name, failure.RunID)
					}
					if !timeoutRestarted {
						deadline = engine.clock.Now().Add(engine.checkTimeout)
						timeoutRestarted = true
					}
					pending = true
				case "cancel", "cancelled":
					return engine.park(ctx, gitRoot, item, checksFailedBlocker(report))
				default:
					pending = true
				}
			}
			set := evaluateHeadCheckSet(report, rerunAttempts)
			if set.RunFailures > 0 {
				return engine.park(ctx, gitRoot, item, checksFailedBlocker(report))
			}
			if len(set.Pending) > 0 && !slices.Equal(set.Pending, lastWrittenPending) {
				fmt.Fprintf(engine.log, "roundfix: checks: Delivery Queue item %s: waiting for %d check(s): %s\n", item.SpecSlug, len(set.Pending), strings.Join(set.Pending, "; "))
				engine.checkTurn(ctx, gitRoot, item.SpecSlug, set.Pending)
				lastWrittenPending = set.Pending
			}
			lastPending = set.Pending
			awaitedMergeState = report.MergeState
			if report.Mergeable == "UNKNOWN" {
				awaitedMergeState = "UNKNOWN"
			}
			if awaitedMergeState == "BLOCKED" || awaitedMergeState == "UNKNOWN" || awaitedMergeState == "BEHIND" {
				pending = true
			}
			if !pending && len(set.Pending) == 0 {
				fmt.Fprintf(engine.log, "roundfix: checks: Delivery Queue item %s: %d check(s) completed for %s\n", item.SpecSlug, set.Members, head)
				return engine.setStage(ctx, gitRoot, item, store.DeliveryStageMerging)
			}
		} else {
			if ctx.Err() != nil {
				return fmt.Errorf("read current-head checks: %w", err)
			}
			if err.Error() != lastReadError {
				fmt.Fprintf(engine.log, "roundfix: checks: Delivery Queue item %s: read failed: %s\n", item.SpecSlug, err)
				lastReadError = err.Error()
			}
		}
		remaining := deadline.Sub(engine.clock.Now())
		if remaining <= 0 {
			// Parking leaves the Pull Request, CI runs and branch as they are;
			// this deadline neither abandons nor cancels external work.
			return engine.park(ctx, gitRoot, item, checksTimeoutBlocker(engine.checkTimeout, lastPending, awaitedMergeState))
		}
		wait := min(engine.checkInterval, remaining)
		if err := engine.sleeper.Sleep(ctx, wait); err != nil {
			return fmt.Errorf("wait for current-head checks: %w", err)
		}
	}
}

func (engine *Engine) mergeCandidate(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem) error {
	workDir, err := itemWorkDir(*item)
	if err != nil {
		return err
	}
	authorized, err := engine.authorized(ctx, workDir, item.SpecSlug)
	if err != nil {
		return err
	}
	if !authorized {
		return engine.park(ctx, gitRoot, item, BlockerUnauthorized)
	}
	head, err := candidateHead(*item)
	if err != nil {
		return err
	}
	if engine.correctionSigns != nil {
		check, err := engine.correctionSigns.CheckCorrectionSigns(ctx, gitRoot, workDir, item.SpecSlug, head)
		if err != nil && check.Required {
			return fmt.Errorf("check Correction Signs: %w", err)
		}
		if check.Required && len(check.Undeclared) != 0 {
			return engine.park(ctx, gitRoot, item, BlockerDefectClassUndeclared+": "+strings.Join(check.Undeclared, ", "))
		}
	}
	intent, unmatched, err := engine.actionIntent(ctx, gitRoot, item.SpecSlug, store.DeliveryActionMerge)
	if err != nil {
		return err
	}
	if !unmatched {
		intent, err = engine.store.RecordDeliveryActionIntent(ctx, gitRoot, item.SpecSlug, store.DeliveryActionMerge)
		if err != nil {
			return fmt.Errorf("record merge intent: %w", err)
		}
	}
	result, err := engine.pullRequests.WithWorkDir(workDir).MergePullRequest(ctx, item.PullRequestNumber, head)
	if err != nil {
		var refusal MergePolicyRefusalError
		if errors.As(err, &refusal) {
			key := item.SpecSlug + "@" + head
			if !engine.policyRefusals[key] {
				if engine.policyRefusals == nil {
					engine.policyRefusals = make(map[string]bool)
				}
				engine.policyRefusals[key] = true
				fmt.Fprintf(engine.log, "roundfix: merge refused by branch policy: Delivery Queue item %s; checking again\n", item.SpecSlug)
				return engine.setStage(ctx, gitRoot, item, store.DeliveryStageChecking)
			}
		}
		var mismatch PullRequestHeadMismatchError
		if errors.As(err, &mismatch) {
			return engine.park(ctx, gitRoot, item, BlockerReviewStale)
		}
		return fmt.Errorf("merge pull request: %w", err)
	}
	if strings.TrimSpace(result.PullRequest.HeadSHA) != head {
		return engine.park(ctx, gitRoot, item, BlockerReviewStale)
	}
	mergeCommit := strings.TrimSpace(result.PullRequest.MergeCommit)
	if mergeCommit == "" {
		return errors.New("merge pull request: merge commit is empty")
	}
	if err := engine.recordReceipt(ctx, intent.ID, mergeCommit); err != nil {
		return err
	}
	item.MergeCommit = mergeCommit
	return engine.setStage(ctx, gitRoot, item, store.DeliveryStageMerged)
}

func (engine *Engine) pullRequestOwnedByAnotherItem(
	ctx context.Context,
	gitRoot string,
	specSlug string,
	pullRequestNumber string,
) (bool, error) {
	queue, found, err := engine.store.DeliveryQueue(ctx, gitRoot)
	if err != nil {
		return false, fmt.Errorf("check pull request ownership: %w", err)
	}
	if !found {
		return false, errors.New("check pull request ownership: Delivery Queue does not exist")
	}
	for _, other := range queue.Items {
		if other.SpecSlug != specSlug && other.PullRequestNumber == pullRequestNumber {
			return true, nil
		}
	}
	return false, nil
}

func (engine *Engine) authorized(ctx context.Context, workDir, specSlug string) (bool, error) {
	authorization, err := engine.authorizer.Authorization(ctx, workDir, specSlug)
	if err != nil {
		return false, fmt.Errorf("read delivery authorization: %w", err)
	}
	for _, required := range []string{"push", "pull_request", "merge"} {
		if !slices.Contains(authorization.Operations, required) {
			return false, nil
		}
	}
	return true, nil
}

func (engine *Engine) actionIntent(
	ctx context.Context,
	gitRoot string,
	specSlug string,
	action store.DeliveryAction,
) (store.DeliveryActionIntent, bool, error) {
	intents, err := engine.store.UnmatchedDeliveryActionIntents(ctx, gitRoot)
	if err != nil {
		return store.DeliveryActionIntent{}, false, fmt.Errorf("list unmatched Delivery Action intents: %w", err)
	}
	var match store.DeliveryActionIntent
	found := false
	for _, intent := range intents {
		if intent.SpecSlug != specSlug || intent.Action != action {
			continue
		}
		if found {
			return store.DeliveryActionIntent{}, false, fmt.Errorf("found more than one unmatched %q intent", action)
		}
		match = intent
		found = true
	}
	return match, found, nil
}

func (engine *Engine) recordReceipt(ctx context.Context, intentID int64, result string) error {
	if _, err := engine.store.RecordDeliveryActionReceipt(ctx, intentID, result); err != nil {
		return fmt.Errorf("record Delivery Action receipt: %w", err)
	}
	return nil
}

func (engine *Engine) setStage(
	ctx context.Context,
	gitRoot string,
	item *store.DeliveryQueueItem,
	stage store.DeliveryStage,
) error {
	item.Stage = stage
	item.Blocker = ""
	if err := engine.store.UpdateDeliveryQueueItem(ctx, gitRoot, *item); err != nil {
		return fmt.Errorf("persist stage %q: %w", stage, err)
	}
	return nil
}

func (engine *Engine) park(ctx context.Context, gitRoot string, item *store.DeliveryQueueItem, blocker string) error {
	delete(engine.baseUpdates, item.SpecSlug)
	item.Stage = store.DeliveryStageParked
	item.Blocker = blocker
	if err := engine.store.UpdateDeliveryQueueItem(ctx, gitRoot, *item); err != nil {
		return fmt.Errorf("park item as %q: %w", blocker, err)
	}
	return nil
}

func itemWorkDir(item store.DeliveryQueueItem) (string, error) {
	workDir := strings.TrimSpace(item.Worktree)
	if workDir == "" {
		return "", errors.New("recorded item worktree is missing")
	}
	return workDir, nil
}

func earlierCandidate(item store.DeliveryQueueItem, head string) bool {
	if head == "" {
		return false
	}
	for index, candidate := range item.CandidateCommits {
		if index < len(item.CandidateCommits)-1 && candidate == head {
			return true
		}
	}
	return false
}

func candidateHead(item store.DeliveryQueueItem) (string, error) {
	if len(item.CandidateCommits) == 0 {
		return "", errors.New("candidate head is missing")
	}
	head := strings.TrimSpace(item.CandidateCommits[len(item.CandidateCommits)-1])
	if head == "" {
		return "", errors.New("candidate head is empty")
	}
	return head, nil
}

func validatePublication(publication Publication) error {
	switch {
	case strings.TrimSpace(publication.Remote) == "":
		return errors.New("plan publication: remote is required")
	case strings.TrimSpace(publication.HeadBranch) == "":
		return errors.New("plan publication: PR Head Branch is required")
	case strings.TrimSpace(publication.BaseBranch) == "":
		return errors.New("plan publication: base branch is required")
	case strings.TrimSpace(publication.HeadBranch) == strings.TrimSpace(publication.BaseBranch):
		return errors.New("plan publication: PR Head Branch cannot be the base branch")
	case strings.TrimSpace(publication.Title) == "":
		return errors.New("plan publication: pull request title is required")
	default:
		return nil
	}
}

type realClock struct{}

func (realClock) Now() time.Time {
	return time.Now()
}

type realSleeper struct{}

func (realSleeper) Sleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func prerequisitePark(blocker string) bool {
	name, _, _ := strings.Cut(blocker, ":")
	return name == BlockerPrerequisiteUnmerged
}

func (engine *Engine) releasePrerequisites(ctx context.Context, gitRoot string, queue *store.DeliveryQueue) error {
	if engine.prerequisites == nil {
		return nil
	}
	for index := range queue.Items {
		item := &queue.Items[index]
		if item.Stage != store.DeliveryStageParked || !prerequisitePark(item.Blocker) {
			continue
		}
		unmet, err := engine.prerequisites.UnmetPrerequisites(ctx, gitRoot, item.SpecSlug)
		if err != nil {
			return fmt.Errorf("read prerequisites for %q: %w", item.SpecSlug, err)
		}
		if len(unmet) == 0 {
			if err := engine.setStage(ctx, gitRoot, item, store.DeliveryStageQueued); err != nil {
				return err
			}
			fmt.Fprintf(engine.log, "roundfix: prerequisite release: Delivery Queue item %s: all prerequisites merged\n", item.SpecSlug)
		}
	}
	return nil
}

func blockerMatches(blocker, name string) bool {
	return blocker == name || strings.HasPrefix(blocker, name+":")
}

// secretRewritePaths extracts paths from the blocker's Secret Match entries.
// Line numbers belong to earlier commits, so only paths bound the proof.
func secretRewritePaths(blocker string) []string {
	var paths []string
	for _, entry := range strings.Split(strings.TrimPrefix(blocker, BlockerSecretFound+": "), ", ") {
		locationEnd := strings.LastIndex(entry, ": ")
		if locationEnd < 0 {
			continue
		}
		location := entry[:locationEnd]
		lineStart := strings.LastIndexByte(location, ':')
		if lineStart <= 0 {
			continue
		}
		line, err := strconv.Atoi(location[lineStart+1:])
		if err != nil || line < 1 {
			continue
		}
		path := location[:lineStart]
		if !slices.Contains(paths, path) {
			paths = append(paths, path)
		}
	}
	return paths
}
