// Suite: Verification diagnostic paths.
// Invariant: every component is inspected from the volume root on each platform.
package runcause

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPathComponentsWalkFromTheVolumeRoot(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, path, volume string
		separator          byte
		want               []string
	}{
		{"unix", "/home/run/diagnostic.log", "", '/', []string{"/home", "/home/run", "/home/run/diagnostic.log"}},
		{"windows drive", `C:\Users\run\diagnostic.log`, "C:", '\\', []string{`C:\Users`, `C:\Users\run`, `C:\Users\run\diagnostic.log`}},
		{"windows share", `\\host\share\run\diagnostic.log`, `\\host\share`, '\\', []string{`\\host\share\run`, `\\host\share\run\diagnostic.log`}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := pathComponents(test.path, test.volume, test.separator); !slices.Equal(got, test.want) {
				t.Fatalf("components = %q, want %q", got, test.want)
			}
		})
	}
}

// Exercise the open itself, after the caller has inspected a valid file.
func TestDiagnosticOpenRefusesReplacedComponents(t *testing.T) {
	t.Parallel()
	for _, component := range []string{"parent", "leaf"} {
		t.Run(component, func(t *testing.T) {
			t.Parallel()
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"run", "other"} {
				if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(dir, "run", "verification.log")
			writeCauseFile(t, path, "inside")
			original, err := openDiagnostic(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := original.Close(); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, "other", "verification.log")
			writeCauseFile(t, target, "outside")
			replaced := path
			if component == "parent" {
				replaced, target = filepath.Dir(path), filepath.Dir(target)
			}
			if err := os.Rename(replaced, replaced+".saved"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, replaced); err != nil {
				t.Fatal(err)
			}
			if file, err := openDiagnostic(path); err == nil {
				_ = file.Close()
				t.Fatal("opened a diagnostic through a replaced " + component)
			}
		})
	}
}
