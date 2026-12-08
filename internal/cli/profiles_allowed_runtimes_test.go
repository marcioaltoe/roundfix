package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfilesValidateListsOnlyAllowedRuntimes(t *testing.T) {
	t.Parallel()
	home, repo := withCLIWorkspace(t)
	if err := os.MkdirAll(filepath.Join(home, ".roundfix"), 0700); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(home, ".roundfix", "config.yml"), "runs:\n  allowed_runtimes: [codex]\n")
	mustWrite(t, filepath.Join(repo, ".roundfixrc.yml"), "profiles:\n  backend:\n    preferred: {runtime: codex, model: chosen-model, reasoning_effort: high}\n    fallbacks:\n      - {runtime: claude, model: sonnet, reasoning_effort: high}\n")
	runner := withSuccessfulProfilesConfigureProof(t)
	var stdout, stderr bytes.Buffer
	if code := runCLI(t, []string{"profiles", "validate", "--json"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit=%d stderr=%s", code, &stderr)
	}
	response := decodeProfilesValidateResponse(t, stdout.String())
	if !response.OK || strings.Contains(stdout.String(), `"claude"`) {
		t.Fatalf("restricted response: %s", &stdout)
	}
	if len(runner.exactRequests) == 0 {
		t.Fatal("no tuples proved")
	}
	for _, req := range runner.exactRequests {
		if req.Runtime.ID != "codex" {
			t.Fatalf("disallowed proof: %+v", req)
		}
	}
}
