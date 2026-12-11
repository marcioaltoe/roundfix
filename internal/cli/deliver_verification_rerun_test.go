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
	run, err := w.store.CreateRun(t.Context(), store.CreateRunRequest{Kind: store.KindImplement, GitRoot: repo, LocalBranch: "ma/widget-flow", HeadSHA: head, SpecSlug: implementTestSlug, Agent: "codex", ArtifactDir: t.TempDir()})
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
		p["task"] = "task_01"
		payload, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.store.AppendRunEvents(t.Context(), []runevent.RunEvent{{RunID: runID, Source: runevent.SourceDaemon, Kind: kind, ReviewIssue: "task_01", Payload: payload}}); err != nil {
			t.Fatal(err)
		}
	}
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
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			f, w := rerunRecoveryFixture(t)
			path := filepath.Join(t.TempDir(), "diagnostic.log")
			mustWrite(t, path, test.diagnostic)
			settlement := map[string]any{"phase": "settled", "status": "failed"}
			if test.kind {
				settlement["failure_kind"] = "verification"
			}
			appendRerunEvidence(t, w, f.run.ID,
				map[string]any{"phase": "failed", "attempt": 2, "command": "check", "classification": test.classification, "diagnostic_path": path})
			if test.mixed {
				work := filepath.Join(t.TempDir(), "work.log")
				mustWrite(t, work, "--- FAIL: TestExample")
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
