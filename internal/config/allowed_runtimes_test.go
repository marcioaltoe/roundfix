package config

import (
	"bytes"
	"path/filepath"
	"roundfix/internal/gittest"
	"strings"
	"testing"
)

func TestAllowedRuntimesRestrictEveryResolvedProfile(t *testing.T) {
	t.Parallel()
	t.Run("loader", func(t *testing.T) {
		for _, tc := range []struct{ value, want string }{{"[codex]", ""}, {"[]", ""}, {"[unknown]", "unknown runtime"}, {"[codex, codex]", "duplicate runtime"}} {
			home, work := t.TempDir(), t.TempDir()
			mustMkdir(t, filepath.Join(home, ".roundfix"))
			mustWrite(t, filepath.Join(home, ".roundfix", "config.yml"), "runs:\n  allowed_runtimes: "+tc.value+"\n")
			loaded, err := Load(LoadOptions{HomeDir: home, WorkDir: work})
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("%s: %v", tc.value, err)
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.value == "[codex]" && (len(loaded.Config.Runs.AllowedRuntimes) != 1 || loaded.Config.Runs.AllowedRuntimes[0] != "codex") {
				t.Fatal("allowlist not loaded")
			}
		}
	})
	t.Run("project ignored", func(t *testing.T) {
		home, work := t.TempDir(), t.TempDir()
		gittest.MarkRepository(t, work)
		mustWrite(t, filepath.Join(work, ".roundfixrc.yml"), "runs:\n  allowed_runtimes: [unknown]\n")
		var stderr bytes.Buffer
		loaded, err := Load(LoadOptions{HomeDir: home, WorkDir: work, Stderr: &stderr})
		if err != nil {
			t.Fatal(err)
		}
		if len(loaded.Config.Runs.AllowedRuntimes) != 0 {
			t.Fatal("project restriction applied")
		}
		if stderr.String() != "config: runs.allowed_runtimes in Project Config is ignored; set runs.allowed_runtimes in User Config\n" {
			t.Fatalf("warning = %q", stderr.String())
		}
	})
	for _, tc := range []struct {
		name      string
		allowed   []string
		preferred string
		fallback  string
		want      string
		fail      bool
	}{
		{"remove fallback", []string{"codex"}, "codex", "claude", "codex", false},
		{"promote fallback", []string{"codex"}, "claude", "codex", "codex", false},
		{"empty category", []string{"codex"}, "claude", "claude", "", true},
		{"unrestricted", nil, "claude", "codex", "claude", false},
		{"empty list", []string{}, "claude", "codex", "claude", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Config{Runs: Runs{AllowedRuntimes: tc.allowed}, Profiles: Profiles{CategoryGeneral: ProfileEntry{Profile: AgentSelectionProfile{Preferred: AgentSelection{Runtime: tc.preferred, Model: "model"}, Fallbacks: []AgentSelection{{Runtime: tc.fallback, Model: "fallback"}}}}}}
			got, err := ResolveProfile(c, CategoryGeneral, nil)
			if tc.fail {
				if err == nil || !strings.Contains(err.Error(), "profile general has no selection whose runtime runs.allowed_runtimes allows (codex)") {
					t.Fatalf("error = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Profile.Preferred.Runtime != tc.want {
				t.Fatalf("preferred = %v", got.Profile.Preferred)
			}
			if len(tc.allowed) > 0 && len(got.Profile.Fallbacks) != 0 {
				t.Fatalf("fallbacks = %v", got.Profile.Fallbacks)
			}
			if len(tc.allowed) == 0 && len(got.Profile.Fallbacks) != 1 {
				t.Fatal("unrestricted fallback lost")
			}
			if len(c.Profiles[CategoryGeneral].Profile.Fallbacks) != 1 {
				t.Fatal("source mutated")
			}
		})
	}
}
