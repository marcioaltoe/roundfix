package gittest

import (
	"testing"
)

func TestASeededRepositoryIsBuiltOnceAndCopiedApart(t *testing.T) {
	t.Parallel()
	builds := 0
	build := func(dir string) {
		builds++
		InitRepo(t, dir, "--initial-branch=main")
		Run(t, dir, "commit", "--allow-empty", "-m", "seed")
	}
	first := SeededRepository(t, t.Name(), build)
	second := SeededRepository(t, t.Name(), build)
	if builds != 1 {
		t.Fatalf("builds = %d, want 1", builds)
	}
	if first == second {
		t.Fatal("copies share a directory")
	}
	head := Run(t, second, "rev-parse", "HEAD")
	Run(t, first, "commit", "--allow-empty", "-m", "independent")
	if got := Run(t, second, "rev-parse", "HEAD"); got != head {
		t.Fatalf("second HEAD changed: %s", got)
	}
	if got := Run(t, first, "rev-parse", "HEAD"); got == head {
		t.Fatal("first HEAD did not change")
	}
}
