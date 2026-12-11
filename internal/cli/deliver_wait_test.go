// Boundary: public CLI, real temporary store and state files; fake owner proof and polling.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	"roundfix/internal/delivery"
	"roundfix/internal/runevent"
	"roundfix/internal/store"
)

func TestDeliverWaitReproducesSurfaceTranscriptNoQueue(t *testing.T) {
	t.Parallel()
	newImplementWorkspace(t, []implementSeed{{id: "task_01"}})
	var out, diag bytes.Buffer
	code := runCLI(t, []string{"deliver", "wait"}, &out, &diag)
	if code != 0 || out.String() != "Queue: none\n" || diag.String() != "" {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, &out, &diag)
	}
}
func TestDeliverWaitReproducesSurfaceTranscriptUsageError(t *testing.T) {
	t.Parallel()
	var out, diag bytes.Buffer
	code := runCLI(t, []string{"deliver", "wait", "--bogus"}, &out, &diag)
	want := "Preflight failed\n\nReason:\n  flag provided but not defined: -bogus\n\nNo side effects:\n  Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.\n\nUsage:\n  Run 'roundfix deliver wait --help' for usage.\n"
	if code != 2 || out.String() != "" || diag.String() != want {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, &out, &diag)
	}
}
func waitTestQueue(t *testing.T) (string, string) {
	t.Helper()
	home, repo := newDeliveryOwnerStatusQueue(t, os.Getpid(), "owner", store.DeliveryStageChecking, store.DeliveryStageChecking)
	updateCommandDependenciesForTest(t, func(d *commandDependencies) { d.ownerProcesses = &fakeDeliveryOwnerProcesses{} })
	return home, repo
}
func setWaitItem(t *testing.T, home, repo string, index int, stage store.DeliveryStage) {
	t.Helper()
	db, err := store.Open(t.Context(), home)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	queue, _, err := db.DeliveryQueue(t.Context(), repo)
	if err != nil {
		t.Fatal(err)
	}
	item := queue.Items[index]
	item.Stage = stage
	if stage == store.DeliveryStageParked {
		item.Blocker = delivery.BlockerChecksTimeout
	}
	if stage == store.DeliveryStageMerged {
		item.MergeCommit = "abc123"
	}
	if err := db.UpdateDeliveryQueueItem(t.Context(), repo, item); err != nil {
		t.Fatal(err)
	}
}
func TestDeliverWaitBlocksUntilAnItemParks(t *testing.T) {
	t.Parallel()
	home, repo := waitTestQueue(t)
	polls := 0
	updateCommandDependenciesForTest(t, func(d *commandDependencies) {
		d.attachSleep = func(context.Context) error {
			polls++
			if polls == 1 {
				setWaitItem(t, home, repo, 0, store.DeliveryStageRunning)
			} else {
				setWaitItem(t, home, repo, 0, store.DeliveryStageParked)
			}
			return nil
		}
	})
	var out, diag bytes.Buffer
	code := runCLI(t, []string{"deliver", "wait"}, &out, &diag)
	want := "Event: 0300-example parked environment: checks-timeout; next: resolve the blocker, then run roundfix deliver retry 0300-example\nEvent: 0300-example question: checks-timeout; next: resolve the blocker, then run roundfix deliver retry 0300-example\nQueue: live\nItem: 0300-example parked checks-timeout\nItem: 0301-example checking\n"
	if code != 0 || diag.Len() != 0 || polls != 8 || out.String() != want {
		t.Fatalf("exit=%d polls=%d stdout=%q stderr=%q", code, polls, &out, &diag)
	}
}
func TestDeliverWaitReportsAnEventOnlyOnce(t *testing.T) {
	t.Parallel()
	home, repo := waitTestQueue(t)
	setWaitItem(t, home, repo, 0, store.DeliveryStageParked)
	var first, second, diag bytes.Buffer
	if code := runCLI(t, []string{"deliver", "wait"}, &first, &diag); code != 0 {
		t.Fatal(code, &diag)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	updateCommandDependenciesForTest(t, func(d *commandDependencies) {
		d.attachSleep = func(context.Context) error { cancel(); return ctx.Err() }
	})
	code := runCLIContext(t, ctx, []string{"deliver", "wait"}, &second, &diag)
	if code != 130 || !strings.Contains(first.String(), "Event:") || second.Len() != 0 || diag.Len() != 0 {
		t.Fatalf("exit=%d first=%q second=%q diag=%q", code, &first, &second, &diag)
	}
}
func TestDeliverWaitInterruptedExits130AndRecordsNothing(t *testing.T) {
	t.Parallel()
	home, repo := waitTestQueue(t)
	// Seed an earlier successfully reported event, then interrupt after a new event arrives.
	setWaitItem(t, home, repo, 0, store.DeliveryStageMerged)
	var out, diag bytes.Buffer
	if code := runCLI(t, []string{"deliver", "wait"}, &out, &diag); code != 0 {
		t.Fatal(code)
	}
	path := queueWaitPath(home, repo)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	updateCommandDependenciesForTest(t, func(d *commandDependencies) {
		d.attachSleep = func(context.Context) error {
			setWaitItem(t, home, repo, 1, store.DeliveryStageParked)
			cancel()
			return ctx.Err()
		}
	})
	out.Reset()
	if code := runCLIContext(t, ctx, []string{"deliver", "wait"}, &out, &diag); code != 130 || out.Len() != 0 {
		t.Fatalf("exit=%d stdout=%q", code, &out)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("state changed: %s -> %s (%v)", before, after, err)
	}
	if code := runCLI(t, []string{"deliver", "wait"}, &out, &diag); code != 0 || !strings.Contains(out.String(), "Event: 0301-example parked") {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, &out, &diag)
	}
}
func TestDeliverWaitConcurrentWaitsReportEachEventOnce(t *testing.T) {
	t.Parallel()
	home, repo := waitTestQueue(t)
	setWaitItem(t, home, repo, 0, store.DeliveryStageParked)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	updateCommandDependenciesForTest(t, func(d *commandDependencies) {
		d.attachSleep = func(context.Context) error { cancel(); return ctx.Err() }
	})
	// Both calls share the same repository and state file, with independent output streams.
	var outputs [2]bytes.Buffer
	var diagnostics [2]bytes.Buffer
	var codes [2]int
	var wg sync.WaitGroup
	shared := commandContextForTest(t, ctx)
	for i := range 2 {
		wg.Go(func() { codes[i] = runCLIContext(t, shared, []string{"deliver", "wait"}, &outputs[i], &diagnostics[i]) })
	}
	wg.Wait()
	combined := outputs[0].String() + outputs[1].String()
	if strings.Count(combined, "Event: 0300-example parked") != 1 || strings.Count(combined, "Event: 0300-example question") != 1 {
		t.Fatalf("outputs=%q codes=%v", combined, codes)
	}
	for i := range 2 {
		if (codes[i] != 0 && codes[i] != 130) || diagnostics[i].Len() != 0 {
			t.Fatalf("codes=%v diag=%q", codes, &diagnostics[i])
		}
	}
}
func TestDeliverWaitReportsAnEndedQueueAndAGoneOwner(t *testing.T) {
	t.Parallel()
	for _, ended := range []bool{false, true} {
		t.Run(map[bool]string{false: "gone", true: "ended"}[ended], func(t *testing.T) {
			t.Parallel()
			stage := store.DeliveryStageChecking
			state := "owner-gone; next: roundfix deliver resume"
			if ended {
				stage = store.DeliveryStageMerged
				state = "ended"
			}
			newDeliveryOwnerStatusQueue(t, 1<<30, "absent", stage)
			var out, diag bytes.Buffer
			if code := runCLI(t, []string{"deliver", "wait"}, &out, &diag); code != 0 || !strings.Contains(out.String(), "Queue: "+state+"\n") || diag.Len() != 0 {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, &out, &diag)
			}
		})
	}
}
func TestDeliverWaitPrintsTheJSONForm(t *testing.T) {
	t.Parallel()
	home, repo := waitTestQueue(t)
	setWaitItem(t, home, repo, 0, store.DeliveryStageMerged)
	var out, diag bytes.Buffer
	code := runCLI(t, []string{"deliver", "wait", "--json"}, &out, &diag)
	want := `{"schema":"roundfix-deliver-wait/v1","queue":"live","events":[{"item":"0300-example","kind":"merged","park_class":"","detail":"abc123","next":"none"}],"items":[{"item":"0301-example","stage":"checking","blocker":""}]}` + "\n"
	if code != 0 || out.String() != want || diag.Len() != 0 || !json.Valid(out.Bytes()) {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, &out, &diag)
	}
}
func TestDeliverWaitPrintsNothingWhileItWaits(t *testing.T) {
	t.Parallel()
	home, repo := waitTestQueue(t)
	var out, diag bytes.Buffer
	updateCommandDependenciesForTest(t, func(d *commandDependencies) {
		d.attachSleep = func(context.Context) error {
			if out.Len() != 0 || diag.Len() != 0 {
				t.Errorf("output before event: %q %q", &out, &diag)
			}
			setWaitItem(t, home, repo, 0, store.DeliveryStageMerged)
			return nil
		}
	})
	if code := runCLI(t, []string{"deliver", "wait"}, &out, &diag); code != 0 {
		t.Fatal(code, &diag)
	}
}

type waitBrokenWriter struct{}

func (waitBrokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestDeliverWaitDoesNotRecordUnwrittenOutput(t *testing.T) {
	t.Parallel()
	home, repo := waitTestQueue(t)
	setWaitItem(t, home, repo, 0, store.DeliveryStageMerged)
	var diag bytes.Buffer
	if code := runCLI(t, []string{"deliver", "wait"}, waitBrokenWriter{}, &diag); code != 1 {
		t.Fatal(code, &diag)
	}
	if _, err := os.Stat(queueWaitPath(home, repo)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected snapshot: %v", err)
	}
}

func TestDeliverWaitReportsJournaledDecisionOnce(t *testing.T) {
	t.Parallel()
	home, repo := waitTestQueue(t)
	db, err := store.Open(t.Context(), home)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	queue, _, err := db.DeliveryQueue(t.Context(), repo)
	if err != nil {
		t.Fatal(err)
	}
	item := queue.Items[0]
	item.Stage = store.DeliveryStageRunning
	item.Branch = "feat/decision"
	run, err := db.CreateRunSkippingActiveLock(t.Context(), store.CreateRunRequest{Kind: store.KindImplement, GitRoot: repo, SpecSlug: item.SpecSlug, LocalBranch: item.Branch})
	if err != nil {
		t.Fatal(err)
	}
	item.RunID = run.ID
	if err := db.UpdateDeliveryQueueItem(t.Context(), repo, item); err != nil {
		t.Fatal(err)
	}
	appended := false
	updateCommandDependenciesForTest(t, func(d *commandDependencies) {
		d.attachSleep = func(context.Context) error {
			if appended {
				return nil
			}
			appended = true
			if _, err := db.AppendRunEvent(t.Context(), runevent.RunEvent{RunID: run.ID, Source: runevent.SourceDaemon, Kind: runevent.KindDaemonTask, Payload: []byte(`{"task":"task_01","phase":"settled","decisions_needed":["Choose?"]}`)}); err != nil {
				t.Fatal(err)
			}
			return nil
		}
	})
	var out, diag bytes.Buffer
	if code := runCLI(t, []string{"deliver", "wait"}, &out, &diag); code != 0 || !strings.Contains(out.String(), "Event: 0300-example decision-needed task_01: Choose?; next: roundfix deliver status\n") || diag.Len() != 0 {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, &out, &diag)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	updateCommandDependenciesForTest(t, func(d *commandDependencies) {
		d.attachSleep = func(context.Context) error { cancel(); return ctx.Err() }
	})
	out.Reset()
	if code := runCLIContext(t, ctx, []string{"deliver", "wait"}, &out, &diag); code != 130 || out.Len() != 0 || diag.Len() != 0 {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, &out, &diag)
	}
}
