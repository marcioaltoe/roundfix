package cli

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"roundfix/internal/runevent"
	"roundfix/internal/store"
)

func TestDeliverStatusPrintsEachDecisionNeeded(t *testing.T) {
	t.Parallel()
	home, repo := newImplementWorkspace(t, []implementSeed{{id: "task_01"}})
	db, err := store.Open(t.Context(), home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	queue, err := db.CreateDeliveryQueue(t.Context(), repo, []string{implementTestSlug, "parked", "silent"})
	if err != nil {
		t.Fatal(err)
	}
	appendEvent := func(run store.Run, payload string) {
		t.Helper()
		if _, err := db.AppendRunEvent(t.Context(), runevent.RunEvent{RunID: run.ID, Source: runevent.SourceDaemon, Kind: runevent.KindDaemonTask, Payload: []byte(payload)}); err != nil {
			t.Fatal(err)
		}
	}
	create := func(slug, branch string, kind string) store.Run {
		t.Helper()
		run, err := db.CreateRunSkippingActiveLock(t.Context(), store.CreateRunRequest{Kind: kind, GitRoot: repo, SpecSlug: slug, LocalBranch: branch})
		if err != nil {
			t.Fatal(err)
		}
		return run
	}
	var firstRun store.Run
	for i := range queue.Items {
		item := &queue.Items[i]
		item.Stage, item.Branch = store.DeliveryStageRunning, "feat/"+item.SpecSlug
		if i == 1 {
			item.Stage = store.DeliveryStageParked
		}
		old := create(item.SpecSlug, item.Branch, store.KindImplement)
		appendEvent(old, `{"task":"stale","phase":"settled","decisions_needed":["Old?"]}`)
		run := create(item.SpecSlug, item.Branch, store.KindImplement)
		if i == 0 {
			firstRun = run
		}
		item.RunID = old.ID // Selection follows Run start order, not this stale pointer.
		payload := `{"task":"task_01","phase":"settled"}`
		if i < 2 {
			payload = fmt.Sprintf(`{"task":"task_01","phase":"settled","decisions_needed":["Question %d?"]}`, i+1)
		}
		appendEvent(run, payload)
		appendEvent(run, `{"task":"ignored","phase":"started","decisions_needed":["Not settled?"]}`)
		if i == 1 {
			if _, err := db.CompleteRun(t.Context(), run.ID, store.StateFailed); err != nil {
				t.Fatal(err)
			}
		}
		other := create(item.SpecSlug, "feat/unrelated", store.KindImplement)
		appendEvent(other, `{"task":"wrong-branch","phase":"settled","decisions_needed":["Wrong?"]}`)
		if err := db.UpdateDeliveryQueueItem(t.Context(), repo, *item); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"Decision needed: " + implementTestSlug + " task_01: Question 1?", "Decision needed: parked task_01: Question 2?"}
	lines, err := deliveryDecisionLines(t.Context(), db, repo, queue)
	if err != nil || !reflect.DeepEqual(lines, want) {
		t.Fatalf("lines = %q err=%v want=%q", lines, err, want)
	}
	var out, diag bytes.Buffer
	if code := runCLI(t, []string{"deliver", "status"}, &out, &diag); code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, &diag)
	}
	var got []string
	lastRun, firstDecision := -1, -1
	for i, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "Run:") {
			lastRun = i
		}
		if strings.HasPrefix(line, "Decision needed:") {
			if firstDecision < 0 {
				firstDecision = i
			}
			got = append(got, line)
		}
	}
	if !reflect.DeepEqual(got, want) || firstDecision <= lastRun {
		t.Fatalf("stdout = %s, want decisions %q after Runs", &out, want)
	}
	appendEvent(firstRun, `{"task":"task_02","phase":"settled","decisions_needed":["Next?","Last?"]}`)
	ordered := []string{want[0], "Decision needed: " + implementTestSlug + " task_02: Next?", "Decision needed: " + implementTestSlug + " task_02: Last?", want[1]}
	lines, err = deliveryDecisionLines(t.Context(), db, repo, queue)
	if err != nil || !reflect.DeepEqual(lines, ordered) {
		t.Fatalf("event order = %q err=%v want=%q", lines, err, ordered)
	}
}
