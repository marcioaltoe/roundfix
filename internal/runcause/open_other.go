//go:build !unix

package runcause

import "os"

// openDiagnostic opens the diagnostic; the caller's descriptor check refuses
// anything but a regular file.
func openDiagnostic(path string) (*os.File, error) {
	return os.Open(path)
}
