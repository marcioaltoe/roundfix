//go:build !unix

package runcause

import (
	"os"
	"path/filepath"
)

// Resolve each name relative to its pinned parent. Root permits links to
// siblings, so check identity before descending or returning the file.
func openDiagnostic(path string) (*os.File, error) {
	volume := filepath.VolumeName(path)
	parent, err := os.OpenRoot(volume + string(filepath.Separator))
	if err != nil {
		return nil, err
	}
	defer func() { _ = parent.Close() }()
	for _, current := range pathComponents(path, volume, filepath.Separator) {
		name := filepath.Base(current)
		before, err := parent.Lstat(name)
		if err != nil || before.Mode()&os.ModeSymlink != 0 {
			return nil, os.ErrNotExist
		}
		if current == path {
			file, err := parent.Open(name)
			if err != nil {
				return nil, err
			}
			if after, err := file.Stat(); err != nil || !os.SameFile(before, after) {
				_ = file.Close()
				return nil, os.ErrNotExist
			}
			return file, nil
		}
		child, err := parent.OpenRoot(name)
		if err != nil {
			return nil, err
		}
		_ = parent.Close()
		parent = child
		if after, err := parent.Stat("."); err != nil || !os.SameFile(before, after) {
			return nil, os.ErrNotExist
		}
	}
	return nil, os.ErrNotExist
}
