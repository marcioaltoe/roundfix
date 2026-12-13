//go:build !windows

package authoringguard

import (
	"os"

	"golang.org/x/sys/unix"
)

// Lock the stable checkout directory, never the replaceable settings inode.
func lockSettingsRoot(root *os.Root) (func(), error) {
	f, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return func() { _ = unix.Flock(int(f.Fd()), unix.LOCK_UN); _ = f.Close() }, nil
}
