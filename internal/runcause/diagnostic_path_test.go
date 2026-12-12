// Suite: Verification diagnostic paths.
// Invariant: every component is inspected from the volume root on each platform.
package runcause

import (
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
