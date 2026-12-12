//go:build unix

package runcause

import (
	"os"
	"syscall"
)

// openDiagnostic opens without blocking, so a FIFO with no writer returns at
// once and the caller's descriptor check refuses it. A regular file reads
// the same with the flag set.
func openDiagnostic(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
