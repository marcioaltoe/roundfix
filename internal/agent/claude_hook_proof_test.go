package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"roundfix/internal/testfixture"
	"roundfix/internal/testwait"
)

func hookProbeSettings() []byte {
	return []byte(`{"hooks":{"PreToolUse":[{"matcher":"Write|Edit","hooks":[{"type":"command","command":"printf '%s' \"$ROUNDFIX_RUN_ID\" > hook-probe"}]}]}}`)
}

func TestTheHookProbeSettingsHoldAWriteEditHandler(t *testing.T) {
	t.Parallel()
	var settings struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct {
				Type    string
				Command string
			}
		}
	}
	if err := json.Unmarshal(hookProbeSettings(), &settings); err != nil {
		t.Fatal(err)
	}
	groups := settings.Hooks["PreToolUse"]
	if len(settings.Hooks) != 1 || len(groups) != 1 {
		t.Fatalf("unexpected groups: %+v", settings)
	}
	group := groups[0]
	if group.Matcher != "Write|Edit" || len(group.Hooks) != 1 {
		t.Fatalf("unexpected handler: %+v", group)
	}
	if group.Hooks[0].Type != "command" || group.Hooks[0].Command != "printf '%s' \"$ROUNDFIX_RUN_ID\" > hook-probe" {
		t.Fatalf("unexpected command: %+v", group.Hooks)
	}
}

// Sequential: sets the process-wide Run Marker.
func TestAClaudeAgentSessionHookSeesTheRunMarker(t *testing.T) {
	if os.Getenv("ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF") != "1" {
		t.Skip("set ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1 for the local live proof")
	}
	claude := testfixture.RequireTool(t, "claude")
	acpx := testfixture.RequireTool(t, "acpx")
	testfixture.RequireTool(t, "npx")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	version, err := exec.CommandContext(ctx, claude, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("Claude version: %v: %s", err, version)
	}
	t.Logf("Claude Code: %s; adapter: %s@%s", strings.TrimSpace(string(version)), ClaudeAdapterPackage, PinnedClaudeAdapterVersion)
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".claude", "settings.json"), hookProbeSettings(), 0600); err != nil {
		t.Fatal(err)
	}
	const marker = "roundfix-hook-proof"
	t.Setenv("ROUNDFIX_RUN_ID", marker)
	runtime, err := RuntimeFor(RuntimeOptions{Agent: "claude", Model: "sonnet", ReasoningEffort: "medium"})
	if err != nil {
		t.Fatal(err)
	}
	runner := &ACPXRunner{Command: acpx}
	session := SessionRef{Name: fmt.Sprintf("hook-proof-%d", time.Now().UnixNano()), WorkDir: dir}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), testwait.Bound(t))
		defer stop()
		if err := runner.EndSession(cleanup, runtime, session); err != nil {
			t.Logf("session cleanup: %v", err)
		}
	}()
	_, err = runner.Run(ctx, ExecuteRequest{
		Runtime: runtime, Session: session, RunID: marker, GitRoot: dir,
		LogPath: filepath.Join(dir, "session.log"), StopGrace: testwait.Bound(t),
		Prompt: "Work only inside this disposable working directory: " + dir + ". Do not read or write outside it. Use Write to create exactly one file named prompted.txt containing proof. Do not use a shell to create it. Then stop.",
	}, newCaptureSink(""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "prompted.txt")); err != nil {
		t.Fatalf("prompted file missing: %v", err)
	}
	probe, err := os.ReadFile(filepath.Join(dir, "hook-probe"))
	if os.IsNotExist(err) {
		t.Log("observed: hooks-not-loaded")
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if string(probe) != marker {
		t.Fatalf("hook marker = %q, want %q", probe, marker)
	}
	t.Log("observed: marker-seen")
}
