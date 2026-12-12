//go:build unix

// Suite: Verification diagnostic opening.
// Invariant: a FIFO diagnostic never blocks its reader.

package runcause

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestADiagnosticFIFOOpensWithoutWaitingForAWriter(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "diagnostic.log")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatalf("create named pipe: %v", err)
	}
	// A blocking open would wait here until the test deadline: no writer ever opens it.
	file, err := openDiagnostic(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().IsRegular() {
		t.Fatalf("FIFO reported as a regular file: %v", info.Mode())
	}
}
