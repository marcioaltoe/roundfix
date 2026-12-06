package daemon

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"roundfix/internal/runevent"
	"roundfix/internal/spec"
)

func TestSettlementJournalsEachDecisionNeeded(t *testing.T) {
	t.Parallel()
	for _, questions := range []bool{true, false} {
		t.Run(map[bool]string{true: "questions", false: "none"}[questions], func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			content := "---\ntask: task_01\nstatus: in_progress\n---\n## Result\n"
			if questions {
				content += "Decision needed: First?\n- Decision needed: Second?\n"
			}
			path := filepath.Join(root, "task_01.md")
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			sink := &captureEventSink{}
			var progress bytes.Buffer
			engine := &Engine{deps: Dependencies{Sink: sink, Now: taskCycleNowForTest, Progress: &progress}}
			task := spec.Task{ID: "task_01", File: "task_01.md", Status: spec.StatusInProgress}
			if err := engine.settleTask(t.Context(), TaskPlan{RunID: "run-test", SpecsRoot: root}, task, 1, spec.StatusCompleted, ""); err != nil {
				t.Fatal(err)
			}
			event := singleEventOfKind(t, sink, runevent.KindDaemonTask)
			var payload map[string]json.RawMessage
			if err := json.Unmarshal(event.Payload, &payload); err != nil {
				t.Fatal(err)
			}
			if string(payload["status"]) != `"completed"` {
				t.Fatalf("payload = %s", event.Payload)
			}
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(body, []byte("status: completed")) {
				t.Fatalf("status not settled: %s", body)
			}
			if event.Summary != "Task task_01 settled completed." {
				t.Fatalf("summary = %q", event.Summary)
			}
			if questions {
				var got []string
				if err := json.Unmarshal(payload["decisions_needed"], &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, []string{"First?", "Second?"}) {
					t.Fatalf("questions = %q", got)
				}
				want := "Task task_01 needs a decision: First?\nTask task_01 needs a decision: Second?\n"
				if progress.String() != want {
					t.Fatalf("progress = %q, want %q", progress.String(), want)
				}
			} else {
				if _, exists := payload["decisions_needed"]; exists {
					t.Fatalf("unexpected questions: %s", event.Payload)
				}
				if string(event.Payload) != `{"phase":"settled","status":"completed","task":"task_01"}` || progress.Len() != 0 {
					t.Fatalf("changed ordinary settlement: %s %q", event.Payload, progress.String())
				}
			}
		})
	}
}
