// Suite: Delivery Verification Rerun recovery and capacity visibility.
// Invariant: only retained environment evidence skips an Agent turn.
// Boundary IN: recovery workflow, Run store, Git carry-forward and CLI status.
// Boundary OUT: the verifier is controlled; no Agent process is started.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"roundfix/internal/daemon"
	"roundfix/internal/runcause"
	"roundfix/internal/runevent"
	"roundfix/internal/spec"
	"roundfix/internal/store"
	runworktree "roundfix/internal/worktree"
)

func rerunRecoveryFixture(t *testing.T, states ...string) (carryForwardFixture, *commandDeliveryWorkflow) {
	t.Helper()

	home, repo := newImplementWorkspace(t, []implementSeed{{id: "task_01", verification: []string{"check kept work"}}})
	w := newItemRecoveryWorkflowForRepository(t, home, repo)
	head := itemRecoveryHead(t, repo)
	// A diagnostic is read only through a path without symbolic links.
	artifactDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	run, err := w.store.CreateRun(t.Context(), store.CreateRunRequest{Kind: store.KindImplement, GitRoot: repo, LocalBranch: "ma/widget-flow", HeadSHA: head, SpecSlug: implementTestSlug, Agent: "codex", ArtifactDir: artifactDir})
	if err != nil {
		t.Fatal(err)
	}
	ref, err := runworktree.Create(t.Context(), runworktree.CreateOptions{UserRoot: repo, Location: t.TempDir(), RunID: run.ID, HeadSHA: head})
	if err != nil {
		t.Fatal(err)
	}
	run, err = w.store.SetRunWorkDir(t.Context(), run.ID, ref.Path)
	if err != nil {
		t.Fatal(err)
	}
	state := store.StateUnresolved
	if len(states) > 0 {
		state = states[0]
	}
	ended, err := w.store.CompleteRun(t.Context(), run.ID, state)
	if err != nil {
		t.Fatal(err)
	}
	f := carryForwardFixture{homeDir: home, repoDir: repo, run: ended.Run, ref: ref}
	w.log = io.Discard

	return f, w
}
func appendRerunEvidence(t *testing.T, w *commandDeliveryWorkflow, runID string, payloads ...map[string]any) {
	t.Helper()
	for _, p := range payloads {
		kind := runevent.KindDaemonVerification
		if p["phase"] == "settled" {
			kind = runevent.KindDaemonTask
		}
		if _, set := p["task"]; !set {
			p["task"] = "task_01"
		}
		payload, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.store.AppendRunEvents(t.Context(), []runevent.RunEvent{{RunID: runID, Source: runevent.SourceDaemon, Kind: kind, ReviewIssue: p["task"].(string), Payload: payload}}); err != nil {
			t.Fatal(err)
		}
	}
}

// rerunDiagnostic writes a diagnostic where the Run writes its Verification output.
func rerunDiagnostic(t *testing.T, run store.Run, name, content string) string {
	t.Helper()
	dir := filepath.Join(run.ArtifactDir, "runs", run.ID, "verification")
	mustMkdir(t, dir)
	path := filepath.Join(dir, name)
	mustWrite(t, path, content)
	return path
}

func TestARerunCandidateNeedsAnEnvironmentCauseForEveryFailedCommand(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, classification, diagnostic string
		mixed, kind, want                bool
	}{
		{"temporary", "temporary", "temporary signal", false, true, true},
		{"signature", "", "no space left on device", false, true, true},
		{"mixed", "temporary", "temporary signal", true, true, false},
		{"work", "", "--- FAIL: TestExample", false, true, false},
		{"legacy", "temporary", "temporary signal", false, false, false},
		{"unobserved", string(runevent.VerificationClassificationUnknown), "no space left on device", false, true, false},
		{"precondition", string(runevent.VerificationClassificationPrecondition), "no space left on device", false, true, false},
		{"vacuous", string(runevent.VerificationClassificationVacuous), "no space left on device", false, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			f, w := rerunRecoveryFixture(t)
			path := rerunDiagnostic(t, f.run, "diagnostic.log", test.diagnostic)
			settlement := map[string]any{"phase": "settled", "status": "failed"}
			if test.kind {
				settlement["failure_kind"] = "verification"
			}
			appendRerunEvidence(t, w, f.run.ID,
				map[string]any{"phase": "failed", "attempt": 2, "command": "check", "classification": test.classification, "diagnostic_path": path})
			if test.mixed {
				work := rerunDiagnostic(t, f.run, "work.log", "--- FAIL: TestExample")
				appendRerunEvidence(t, w, f.run.ID, map[string]any{"phase": "failed", "attempt": 2, "command": "other", "diagnostic_path": work})
			}
			appendRerunEvidence(t, w, f.run.ID, map[string]any{"phase": "verdict", "attempt": 2, "verdict": "failed"}, settlement)
			got, err := w.VerificationRerunCandidate(t.Context(), f.run.ID)
			if err != nil || (got == "task_01") != test.want {
				t.Fatalf("candidate=%q err=%v want=%v", got, err, test.want)
			}
		})
	}
}
func TestARunWithoutItsDiagnosticsYieldsNoRerunCandidate(t *testing.T) {
	t.Parallel()
	f, w := rerunRecoveryFixture(t)
	appendRerunEvidence(t, w, f.run.ID,
		map[string]any{"phase": "failed", "attempt": 2, "classification": "temporary", "diagnostic_path": filepath.Join(t.TempDir(), "gone.log")},
		map[string]any{"phase": "verdict", "attempt": 2, "verdict": "failed"},
		map[string]any{"phase": "settled", "status": "failed", "failure_kind": "verification"})
	if got, err := w.VerificationRerunCandidate(t.Context(), f.run.ID); err != nil || got != "" {
		t.Fatalf("candidate=%q err=%v", got, err)
	}
}

func TestARerunCandidateReadsOnlyTheDiagnosticTailInsideTheRunArtifacts(t *testing.T) {
	t.Parallel()
	table, err := runcause.Load()
	if err != nil {
		t.Fatal(err)
	}
	padding := strings.Repeat("x", int(table.DiagnosticTailBytes)+1)
	for _, test := range []struct {
		name, diagnostic string
		outside, want    bool
	}{
		{"environment in the tail", "--- FAIL: TestExample\n" + padding + "\nno space left on device\n", false, true},
		{"environment before the tail", "no space left on device\n" + padding + "\n--- FAIL: TestExample\n", false, false},
		{"outside the Run artifacts", "no space left on device\n", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			f, w := rerunRecoveryFixture(t)
			path := rerunDiagnostic(t, f.run, "diagnostic.log", test.diagnostic)
			if test.outside {
				path = filepath.Join(t.TempDir(), "diagnostic.log")
				mustWrite(t, path, test.diagnostic)
			}
			appendRerunEvidence(t, w, f.run.ID,
				map[string]any{"phase": "failed", "attempt": 1, "command": "check", "diagnostic_path": path},
				map[string]any{"phase": "verdict", "attempt": 1, "verdict": "failed"},
				map[string]any{"phase": "settled", "status": "failed", "failure_kind": "verification"})
			got, err := w.VerificationRerunCandidate(t.Context(), f.run.ID)
			if err != nil || (got == "task_01") != test.want {
				t.Fatalf("candidate=%q err=%v want=%v", got, err, test.want)
			}
		})
	}
}

func TestARerunCandidateNeedsTheOnlyFailedTaskWithItsWorkInTheRunWorktree(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		want string
	}{
		{"two failed Tasks", ""},
		{"two failed Tasks that kept work", ""},
		{"second failed Task kept no work", "task_01"},
		{"second failed Task in its own Task Worktree", "task_01"},
		{"Task Worktree kept", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			f, w := rerunRecoveryFixture(t)
			path := rerunDiagnostic(t, f.run, "diagnostic.log", "no space left on device\n")
			appendRerunEvidence(t, w, f.run.ID,
				map[string]any{"phase": "failed", "attempt": 1, "command": "check", "diagnostic_path": path},
				map[string]any{"phase": "verdict", "attempt": 1, "verdict": "failed"},
				map[string]any{"phase": "settled", "status": "failed", "failure_kind": "verification"})
			if got, err := w.VerificationRerunCandidate(t.Context(), f.run.ID); err != nil || got != "task_01" {
				t.Fatalf("single failed Task candidate=%q err=%v", got, err)
			}
			switch test.name {
			case "two failed Tasks":
				// A settlement recorded before kept_work counts as kept work.
				appendRerunEvidence(t, w, f.run.ID, map[string]any{"task": "task_02", "phase": "settled", "status": "failed"})
			case "two failed Tasks that kept work":
				// A serial cycle continues past a failed Task and leaves its edits in the same worktree.
				appendRerunEvidence(t, w, f.run.ID, map[string]any{"task": "task_02", "phase": "settled", "status": "failed", "kept_work": true})
			case "second failed Task kept no work":
				appendRerunEvidence(t, w, f.run.ID, map[string]any{"task": "task_02", "phase": "settled", "status": "failed", "kept_work": false})
			case "second failed Task in its own Task Worktree":
				appendRerunEvidence(t, w, f.run.ID, map[string]any{"task": "task_02", "phase": "settled", "status": "failed", "kept_work": true})
				taskPath, ok := taskSessionWorkDir(f.run, "task_02")
				if !ok {
					t.Fatal("no Task Worktree path")
				}
				mustMkdir(t, taskPath)
			case "Task Worktree kept":
				// A Task that failed in a parallel wave keeps its edits in its own Task Worktree.
				taskPath, ok := taskSessionWorkDir(f.run, "task_01")
				if !ok {
					t.Fatal("no Task Worktree path")
				}
				mustMkdir(t, taskPath)
			}
			if got, err := w.VerificationRerunCandidate(t.Context(), f.run.ID); err != nil || got != test.want {
				t.Fatalf("candidate=%q err=%v want=%q", got, err, test.want)
			}
		})
	}
}

type passingRerunVerifier struct{}

func (passingRerunVerifier) Verify(context.Context, daemon.VerifyRequest) (daemon.VerifyResult, error) {
	return daemon.VerifyResult{}, nil
}

func TestARerunSettlementAfterTheRunEndedIsCarriedForward(t *testing.T) {
	t.Parallel()
	for _, state := range []string{store.StateUnresolved, store.StateFailed} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			f, w := rerunRecoveryFixture(t, state)
			runner := &fakeAgentRunner{}
			updateCommandDependenciesForTest(t, func(d *commandDependencies) {
				d.newEngineCollaborators = func() engineCollaborators {
					c := defaultEngineCollaborators()
					c.runner = runner
					c.verifier = passingRerunVerifier{}
					return c
				}
			})
			// Write handed-back work after the Run has its terminal outcome.
			mustMkdir(t, filepath.Join(f.ref.Path, "src"))
			mustWrite(t, filepath.Join(f.ref.Path, "src", "task_01.txt"), "handed-back work\n")
			if err := spec.SetStatus(implementTaskPath(f.ref.Path, "task_01"), spec.StatusFailed); err != nil {
				t.Fatal(err)
			}
			var progress bytes.Buffer
			w.log = &progress
			result, err := w.RerunTaskVerification(commandContextForTest(t, t.Context()), f.run.ID, "task_01")
			if err != nil || !result.Passed {
				t.Fatalf("rerun=%+v err=%v progress=%s", result, err, progress.String())
			}
			if runner.calls != 0 {
				t.Fatalf("Agent prompts=%d", runner.calls)
			}
			carried, err := w.CarryForward(t.Context(), f.repoDir, implementTestSlug, f.run.LocalBranch, f.run.ID)
			if err != nil || len(carried.Runs) != 1 {
				t.Fatalf("carry=%+v err=%v", carried, err)
			}
			events, err := w.store.RunEventsOfKinds(t.Context(), f.run.ID, runevent.KindDaemonVerification)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, event := range events {
				var p map[string]any
				if err := json.Unmarshal(event.Event.Payload, &p); err != nil {
					t.Fatal(err)
				}
				if p["rerun"] == true {
					found = true
				}
			}
			if !found {
				t.Fatal("missing rerun event")
			}
			if !strings.Contains(mustRead(t, implementTaskPath(f.repoDir, "task_01")), "status: completed") {
				t.Fatal("settlement not carried")
			}
		})
	}

}

func TestDeliverStatusListsAVerificationRerunWaitingForCapacity(t *testing.T) {
	t.Parallel()
	f, w := rerunRecoveryFixture(t)
	runner := &fakeAgentRunner{}
	updateCommandDependenciesForTest(t, func(d *commandDependencies) {
		d.newEngineCollaborators = func() engineCollaborators {
			c := defaultEngineCollaborators()
			c.runner = runner
			c.verifier = passingRerunVerifier{}
			return c
		}
	})
	queue, err := w.store.CreateDeliveryQueue(t.Context(), f.repoDir, []string{implementTestSlug})
	if err != nil {
		t.Fatal(err)
	}
	item := queue.Items[0]
	item.Stage = store.DeliveryStageRunning
	item.RunID = f.run.ID
	item.Blocker = "verification-rerun: task_01"
	if err := w.store.UpdateDeliveryQueueItem(t.Context(), f.repoDir, item); err != nil {
		t.Fatal(err)
	}
	lease, err := store.AcquireMachineVerification(t.Context(), f.homeDir, store.MachineVerificationHolder{Kind: store.MachineVerificationHolderRun, RunID: "holder"}, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := lease.Release(); err != nil {
			t.Error(err)
		}
	}()
	ctx, cancel := context.WithCancel(commandContextForTest(t, t.Context()))
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := w.RerunTaskVerification(ctx, f.run.ID, "task_01"); done <- err }()
	defer func() {
		cancel()
		if err := <-done; err == nil {
			t.Error("cancelled waiter returned success")
		}
	}()
	for {
		view, err := store.ReadMachineVerification(t.Context(), f.homeDir)
		if err != nil {
			t.Fatal(err)
		}
		waiting := false
		for _, entry := range view.Entries {
			if entry.State == "waiting" && entry.Holder.RunID == f.run.ID {
				waiting = true
			}
		}
		if waiting {
			break
		}
		select {
		case err := <-done:
			done <- err
			t.Fatalf("rerun ended before capacity: %v", err)
		case <-t.Context().Done():
			t.Fatal(t.Context().Err())
		default:
			runtime.Gosched()
		}
	}
	var out, diag bytes.Buffer
	if code := runCLI(t, []string{"deliver", "status"}, &out, &diag); code != exitOK {
		t.Fatalf("status=%d %s", code, diag.String())
	}
	if !strings.Contains(out.String(), f.run.ID) || !strings.Contains(out.String(), "waiting") || !strings.Contains(out.String(), item.Blocker) {
		t.Fatalf("status=%s", out.String())
	}
	got, _, err := w.store.DeliveryQueue(t.Context(), f.repoDir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Items[0].Stage != store.DeliveryStageRunning || runner.calls != 0 {
		t.Fatalf("waiting item=%+v prompts=%d", got.Items[0], runner.calls)
	}
	// Journal Retention must keep the queued Run and its rerun evidence.
	candidates, err := w.store.TerminalRunPruneCandidates(t.Context(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	pruned, err := w.store.PruneTerminalRuns(t.Context(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range pruned.RunIDs {
		if id == f.run.ID {
			t.Fatal("queued Run journal pruned")
		}
	}
	for _, candidate := range candidates {
		if candidate.RunID == f.run.ID {
			t.Fatalf("queued Run selected for pruning: %+v", candidate)
		}
	}
}
