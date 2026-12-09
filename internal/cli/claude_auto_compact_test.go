package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	roundconfig "roundfix/internal/config"
)

func TestClaudeAutoCompactFindingsFollowTheMatchingRule(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		models   []string
		settings string
		want     []string
	}{
		{"normalization", []string{" Opus[1m] "}, `{"modelSettings":{"OPUS":{"autoCompactWindow":500000}}}`, []string{"OPUS 500000, recommended 300000 or less"}},
		{"exact identifier", []string{"claude-opus-5"}, `{"modelSettings":{"claude-opus-5-1":{"autoCompactWindow":500000}}}`, []string{"claude-opus-5 not set"}},
		{"family", []string{"opus"}, `{"modelSettings":{"claude-opus-5":{"autoCompactWindow":500000},"opus":{"autoCompactWindow":300000}}}`, []string{"claude-opus-5 500000, recommended 300000 or less"}},
		{"unset and high", []string{"opus", "sonnet"}, `{"modelSettings":{"opus":{"autoCompactWindow":500000}}}`, []string{"opus 500000, recommended 300000 or less", "sonnet not set"}},
		{"top level", []string{"opus"}, `{"autoCompactWindow":300000}`, []string{}},
		{"invalid values", []string{"opus", "sonnet"}, `{"autoCompactWindow":"auto","modelSettings":{"sonnet":{"autoCompactWindow":1.5}}}`, []string{`opus "auto" is not a token count`, `sonnet 1.5 is not a token count`}},
		{"unique sorted", []string{"sonnet", "opus", "opus"}, `{}`, []string{"opus not set", "sonnet not set"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := claudeAutoCompactFindings(tc.models, []byte(tc.settings))
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestDoctorReportsClaudeAutoCompactWindows(t *testing.T) {
	t.Parallel()
	home, root := authoringRecommendationFixture(t, "declared")
	configureAuthoringDoctorFixture(t)
	folder := filepath.Join(home, ".claude")
	if err := os.MkdirAll(folder, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "settings.json"), []byte(`{"autoCompactWindow":200000,"modelSettings":{"claude-opus-5":{"autoCompactWindow":500000},"sonnet":{"autoCompactWindow":"auto"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	before, beforeHome := snapshotDoctorPath(t, root), snapshotDoctorPath(t, home)
	var stdout, stderr bytes.Buffer
	code := runCLI(t, []string{"doctor"}, &stdout, &stderr)
	want := `claude-auto-compact: warn (claude-opus-5 500000, recommended 300000 or less; sonnet "auto" is not a token count; next: run /autocompact 300k in Claude on each model named)`
	found := false
	for _, line := range strings.Split(stdout.String(), "\n") {
		if line == want {
			found = true
		}
	}
	if code != 0 || !found {
		t.Fatalf("exit=%d stdout=%s stderr=%s", code, &stdout, &stderr)
	}
	if !reflect.DeepEqual(before, snapshotDoctorPath(t, root)) || !reflect.DeepEqual(beforeHome, snapshotDoctorPath(t, home)) {
		t.Fatal("Doctor changed fixture bytes")
	}
}

// Sequential: changes the process CLAUDE_HOME environment with t.Setenv.
func TestClaudeAutoCompactSettingsStates(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_HOME", home)
	cfg := roundconfig.Builtin()
	models := usedClaudeModels(cfg)
	if len(models) == 0 {
		t.Fatal("built-in profiles must exercise Claude")
	}
	for _, tc := range []struct {
		name, settings string
		status         CheckStatus
	}{
		{"unset", "", CheckStatusWarn}, {"ok", `{"autoCompactWindow":300000}`, CheckStatusOK},
		{"invalid", `{`, CheckStatusWarn}, {"zero", `{"autoCompactWindow":0}`, CheckStatusWarn},
		{"auto", `{"autoCompactWindow":"auto"}`, CheckStatusWarn},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(home, "settings.json")
			if tc.settings != "" {
				if err := os.WriteFile(path, []byte(tc.settings), 0600); err != nil {
					t.Fatal(err)
				}
			}
			result, report := doctorClaudeAutoCompactResult(roundconfig.Loaded{Config: cfg, HomeDir: home})
			if !report || result.Status != tc.status {
				t.Fatalf("got %+v, %v", result, report)
			}
		})
	}
	result, report := doctorClaudeAutoCompactResult(roundconfig.Loaded{Config: cfg})
	if !report || result.Status != CheckStatusSkipped {
		t.Fatalf("unknown home: %+v", result)
	}
	cfg.Profiles = roundconfig.Profiles{}
	if _, report := doctorClaudeAutoCompactResult(roundconfig.Loaded{Config: cfg, HomeDir: home}); report {
		t.Fatal("reported without Claude models")
	}
}
