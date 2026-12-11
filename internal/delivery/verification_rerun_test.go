// Suite: Verification Reruns at the queue owner boundary.
// Invariant: environment-only retries spend no Agent turn and carry before reentry.
// Boundary IN: the delivery engine and real queue store.
// Boundary OUT: Agent execution and recovery use the retry workflow fakes.
package delivery

import (
	"context"
	"reflect"
	"roundfix/internal/store"
	"testing"
)

func TestRetryRerunsTheVerificationOfAnEnvironmentFailure(t *testing.T) {
	t.Parallel()
	testVerificationRerun(t, "task_01", VerificationRerunResult{Passed: true}, false, store.DeliveryStageReviewing, 0)
}
func TestRetryParksAnEnvironmentFailureThatRepeats(t *testing.T) {
	t.Parallel()
	testVerificationRerun(t, "task_01", VerificationRerunResult{Environment: true}, false, store.DeliveryStageParked, 0)
}
func TestRetryTakesTheAgentTurnWhenTheWorkFailed(t *testing.T) {
	t.Parallel()
	testVerificationRerun(t, "task_01", VerificationRerunResult{}, false, store.DeliveryStageParked, 1)
}
func TestRetryTakesTheAgentTurnWhenTheTaskIsNotACandidate(t *testing.T) {
	t.Parallel()
	testVerificationRerun(t, "", VerificationRerunResult{}, false, store.DeliveryStageParked, 1)
}
func TestClassifyParkClassesAVerificationRerunEnvironmentBlockerAsEnvironment(t *testing.T) {
	t.Parallel()
	item := store.DeliveryQueueItem{SpecSlug: "retry", Blocker: BlockerVerificationRerunEnvironment + ": task_01"}
	if got := ClassifyPark(store.DeliveryQueue{}, item); got.Class != ParkClassEnvironment {
		t.Fatalf("classification = %+v", got)
	}
}
func TestRetryCarriesRerunForwardBeforeReenteringTheRun(t *testing.T) {
	t.Parallel()
	testVerificationRerun(t, "task_01", VerificationRerunResult{Passed: true}, true, store.DeliveryStageParked, 1)
}
func testVerificationRerun(t *testing.T, task string, result VerificationRerunResult, unfinished bool, stage store.DeliveryStage, turns int) {
	t.Helper()
	ctx := context.Background()
	db := openDeliveryEngineStore(t, ctx)
	const root = "/repo-rerun"
	item := seedParkedRetryItem(t, ctx, db, root, "rerun", BlockerRunUnresolved)
	item.Stage = store.DeliveryStageRunning
	item.Blocker = ""
	if err := db.UpdateDeliveryQueueItem(ctx, root, item); err != nil {
		t.Fatal(err)
	}
	state := ItemState{Head: "settled-head"}
	if unfinished {
		state.UnfinishedTasks = []string{"task_02"}
	}
	recovery := &fakeItemRecovery{rerunTask: task, rerunResult: result, states: []ItemState{state}}
	recovery.onRerun = func() {
		got := readDeliveryQueue(t, ctx, db, root).Items[0]
		if got.Blocker != "verification-rerun: task_01" || got.Stage != store.DeliveryStageRunning {
			t.Fatalf("running rerun = %+v", got)
		}
	}
	workflow := newFakeDeliveryWorkflow()
	workflow.runs[item.SpecSlug] = RunResult{RunID: "agent-run", Outcome: RunOutcomeUnresolved}
	engine := newRetryDeliveryEngine(db, workflow, nil, recovery, newFakeDeliveryBoundary())
	if err := engine.runCandidate(ctx, root, &item); err != nil {
		t.Fatal(err)
	}
	got := readDeliveryQueue(t, ctx, db, root).Items[0]
	if got.Stage != stage {
		t.Fatalf("stage = %s, want %s", got.Stage, stage)
	}
	if result.Environment && got.Blocker != BlockerVerificationRerunEnvironment+": task_01" {
		t.Fatalf("blocker = %s", got.Blocker)
	}
	if task != "" && recovery.rerunCalls != 1 {
		t.Fatalf("rerun calls=%d", recovery.rerunCalls)
	}
	if task == "" && recovery.rerunCalls != 0 {
		t.Fatal("ineligible rerun")
	}
	runCalls := 0
	for _, event := range workflow.events[item.SpecSlug] {
		if event == "run" {
			runCalls++
		}
	}
	if runCalls != turns {
		t.Fatalf("Agent turns=%d want %d; events=%v", runCalls, turns, workflow.events)
	}
	if result.Passed && !reflect.DeepEqual(recovery.events, []string{"rerun", "carry-forward", "inspect"}) {
		t.Fatalf("order=%v", recovery.events)
	}
}
