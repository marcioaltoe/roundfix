//go:build unix

package runcause

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Keep each directory pinned until its child is open. O_NOFOLLOW protects
// only the last component of an openat, so pass one name at a time.
func openDiagnostic(path string) (*os.File, error) {
	const flags = unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK
	fd, err := unix.Open("/", flags|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: "/", Err: err}
	}
	for _, current := range pathComponents(path, "", filepath.Separator) {
		mode := flags
		if current != path {
			mode |= unix.O_DIRECTORY
		}
		next, err := unix.Openat(fd, filepath.Base(current), mode, 0)
		_ = unix.Close(fd)
		if err != nil {
			if err == unix.ELOOP || err == unix.ENOTDIR {
				return nil, os.ErrNotExist
			}
			return nil, &os.PathError{Op: "openat", Path: current, Err: err}
		}
		fd = next
	}
	return os.NewFile(uintptr(fd), path), nil
}
