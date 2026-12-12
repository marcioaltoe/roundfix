//go:build unix

// Suite: Delivery Verification Rerun diagnostics that are not regular files.
// Invariant: a diagnostic replaced by a FIFO never blocks the queue owner.
// Boundary IN: recovery workflow and Run store.
// Boundary OUT: no Agent or verifier runs.
package cli

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestARerunCandidateRefusesAFIFODiagnosticWithoutBlocking(t *testing.T) {
	t.Parallel()
	f, w := rerunRecoveryFixture(t)
	path := rerunDiagnostic(t, f.run, "diagnostic.log", "no space left on device\n")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatalf("create named pipe %s: %v", filepath.Base(path), err)
	}
	appendRerunEvidence(t, w, f.run.ID,
		map[string]any{"phase": "failed", "attempt": 1, "classification": "temporary", "command": "check", "diagnostic_path": path},
		map[string]any{"phase": "verdict", "attempt": 1, "verdict": "failed"},
		map[string]any{"phase": "settled", "status": "failed", "failure_kind": "verification"})
	// No writer ever opens the FIFO, so reading it would block until the test deadline.
	if got, err := w.VerificationRerunCandidate(t.Context(), f.run.ID); err != nil || got != "" {
		t.Fatalf("candidate=%q err=%v", got, err)
	}
}
