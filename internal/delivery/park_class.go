package delivery

import (
	"strings"

	"roundfix/internal/store"
)

// retiredLaneContainerBlocker is a blocker that only versions before the
// Linux Lane was retired recorded. Nothing produces it.
const retiredLaneContainerBlocker = "linux-lane-container"

const BlockerVerificationRerunEnvironment = "verification-rerun-environment"

type ParkClass string

const (
	ParkClassDependency    ParkClass = "dependency"
	ParkClassConflict      ParkClass = "conflict"
	ParkClassEnvironment   ParkClass = "environment"
	ParkClassFlakyCheck    ParkClass = "flaky-check"
	ParkClassFinding       ParkClass = "finding"
	ParkClassBudget        ParkClass = "budget"
	ParkClassReview        ParkClass = "review"
	ParkClassAuthorization ParkClass = "authorization"
	ParkClassUnclassified  ParkClass = "unclassified"
)

type ParkClassification struct {
	Class ParkClass
	Next  string
}

// ClassifyPark supplies the same operator action to status and the Pending Question.
func ClassifyPark(queue store.DeliveryQueue, item store.DeliveryQueueItem) ParkClassification {
	classification := ParkClassification{
		Class: ParkClassUnclassified,
		Next:  "resolve the blocker, then run roundfix deliver retry " + item.SpecSlug,
	}
	blocker, detail, _ := strings.Cut(item.Blocker, ":")
	switch blocker {
	case BlockerPrerequisiteUnmerged:
		classification.Class = ParkClassDependency
		prerequisites := strings.Split(strings.TrimSpace(detail), ", ")
		for _, slug := range prerequisites {
			for _, prerequisite := range queue.Items {
				if prerequisite.SpecSlug == slug && prerequisite.Stage == store.DeliveryStageParked {
					classification.Next = "run roundfix deliver retry " + slug + "; " + item.SpecSlug + " returns to the queue once " + slug + " is merged"
					return classification
				}
			}
		}
		classification.Next = "deliver or merge " + strings.TrimSpace(detail) + ", then run roundfix deliver retry " + item.SpecSlug
	case BlockerNumberedFileCollision:
		classification.Class = ParkClassConflict
		classification.Next = "in " + item.Worktree + ", renumber the item's files the blocker names from its next free number, in the Task declarations on the item branch and in any file the branch holds, or deliver the earlier item it names first and merge the default branch into the item branch; then run roundfix deliver retry " + item.SpecSlug
	case BlockerPullRequestConflict:
		classification.Class = ParkClassConflict
		classification.Next = "merge the default branch into the item branch in " + item.Worktree + ", resolve " + strings.TrimSpace(detail) + ", commit, then run roundfix deliver retry " + item.SpecSlug
	case BlockerPullRequestBehind:
		classification.Class = ParkClassEnvironment
		classification.Next = "run roundfix deliver retry " + item.SpecSlug + " once the base branch stops moving; the retry resumes at checking, which merges the default branch into the item branch again"
	case BlockerRuntimeInfrastructure:
		classification.Class = ParkClassEnvironment
		classification.Next = "run roundfix deliver retry " + item.SpecSlug + "; a retry from runtime-infrastructure is not counted"
	case BlockerDiskFull:
		classification.Class = ParkClassEnvironment
		classification.Next = "free space on the filesystem that holds the path the blocker names: run roundfix gc to trim declared Shared Build Caches and reclaim ended Runs, and remove other files there; then run roundfix deliver retry " + item.SpecSlug + "; a retry from disk-full is not counted"
	case retiredLaneContainerBlocker:
		classification.Class = ParkClassEnvironment
		classification.Next = "run roundfix deliver retry " + item.SpecSlug + "; the Linux Lane was retired, so the gate no longer runs it"
	case BlockerQAEnvironmentPartial:
		classification.Class = ParkClassEnvironment
		classification.Next = "(cd " + item.Worktree + " && roundfix reconcile " + item.RunID +
			" --carry-forward), satisfy the environment-blocked QA rows, run roundfix archive " + item.SpecSlug +
			" --qa-override --approval <source> --reason <text>, then run roundfix deliver retry " + item.SpecSlug
	case BlockerVerificationRerunEnvironment, BlockerChecksTimeout, BlockerItemWorktreeMissing, BlockerDeliveryError:
		classification.Class = ParkClassEnvironment
	case BlockerFlakyCheck:
		classification.Class = ParkClassFlakyCheck
		classification.Next = "the check failed twice in " + strings.TrimSpace(detail) + ", which " + item.SpecSlug +
			" did not change; fix or re-run it, then run roundfix deliver retry " + item.SpecSlug
	case BlockerDefectClassUndeclared:
		if strings.TrimSpace(detail) == "" {
			detail = "<signs>"
		}
		classification.Class = ParkClassFinding
		classification.Next = "declare a Defect Class (plan, implementation, environment, operator or unclear), or not-a-correction for a change that repaired no defect, for " + strings.TrimSpace(detail) + " with roundfix corrections declare --spec " + item.SpecSlug + ", then run roundfix deliver retry " + item.SpecSlug
	case BlockerArchivedItemUnproven:
		classification.Class = ParkClassFinding
		classification.Next = "in " + item.Worktree + ", make the item branch hold the Spec folder or one exact archive commit of the Spec, then run roundfix deliver retry " + item.SpecSlug
	case BlockerSecretFound:
		classification.Class = ParkClassFinding
		classification.Next = "in " + item.Worktree + ", rewrite the item branch from the earliest commit the blocker names so that each named line holds a value no Secret Pattern matches and nothing else in the final tree changes, then run roundfix deliver retry " + item.SpecSlug
	case BlockerRunUnresolved:
		classification.Class = ParkClassFinding
		if strings.Contains(detail, " failed: Task commit carries a secret: ") {
			classification.Next = "if the failed Task's text prescribes the value the blocker locates, amend it in " + item.Worktree +
				" to one no Secret Pattern matches (letters only, or fewer than 20 characters); then run roundfix deliver retry " + item.SpecSlug +
				", whose rerun returns any Secret Match to the Agent as Verification Feedback"
		}
	case BlockerReviewFindings, BlockerCorrectiveSpecRequired, BlockerGateFailed, BlockerChecksFailed, BlockerRevalidationFailed:
		classification.Class = ParkClassFinding
		if blocker == BlockerRevalidationFailed {
			classification.Next = "amend the Spec on its item branch in " + item.Worktree +
				", then run roundfix deliver retry " + item.SpecSlug
		}
	case BlockerRunBudgetExceeded, BlockerQueueDeadline:
		classification.Class = ParkClassBudget
		if blocker == BlockerQueueDeadline {
			classification.Next = "record a new queue for the remaining Specs with roundfix deliver start"
		}
	case BlockerQueueTokenCeiling:
		classification.Class = ParkClassBudget
		classification.Next = "record a new queue for the remaining Specs with roundfix deliver start and a higher --max-tokens"
	case BlockerReviewBlocked, BlockerReviewStale:
		classification.Class = ParkClassReview
		if blocker == BlockerReviewStale {
			classification.Next = "in " + item.Worktree + ", merge into the item branch any commit its Pull Request's head branch holds that the item branch lacks, then run roundfix deliver retry " + item.SpecSlug
		}
	case BlockerUnauthorized:
		classification.Class = ParkClassAuthorization
	}
	return classification
}
