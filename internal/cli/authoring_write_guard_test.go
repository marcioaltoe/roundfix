package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillsInstallReportsTheWriteGuardEntryUnchanged(t *testing.T) {
	t.Parallel()
	_, root := withCLIWorkspace(t)
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", authoringCommandFixture)
	var out, diagnostic bytes.Buffer
	args := []string{"skills", "install", "--target", "project"}
	if code := runCLI(t, args, &out, &diagnostic); code != 0 {
		t.Fatalf("%d: %s", code, &diagnostic)
	}
	out.Reset()
	if code := runCLI(t, args, &out, &diagnostic); code != 0 || !strings.Contains(out.String(), "Authoring Write Guard: .claude/settings.json unchanged\n") {
		t.Fatalf("%d: %s %s", code, &out, &diagnostic)
	}
}
func TestSkillsInstallRemovesTheWriteGuardEntryWithoutADeclaration(t *testing.T) {
	t.Parallel()
	_, root := withCLIWorkspace(t)
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", authoringCommandFixture)
	var out, diagnostic bytes.Buffer
	args := []string{"skills", "install", "--target", "project"}
	if code := runCLI(t, args, &out, &diagnostic); code != 0 {
		t.Fatal(code, &diagnostic)
	}
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", "{}\n")
	out.Reset()
	if code := runCLI(t, args, &out, &diagnostic); code != 0 || !strings.Contains(out.String(), "entry removed") {
		t.Fatal(code, &out, &diagnostic)
	}
	out.Reset()
	if code := runCLI(t, args, &out, &diagnostic); code != 0 || strings.Contains(out.String(), "Authoring Write Guard:") {
		t.Fatal(code, &out, &diagnostic)
	}
}
func TestSkillsInstallRefusesASettingsFileItCannotEdit(t *testing.T) {
	t.Parallel()
	_, root := withCLIWorkspace(t)
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", authoringCommandFixture)
	writeAuthoringCommandFile(t, root, ".claude/settings.json", "{")
	var out, diagnostic bytes.Buffer
	code := runCLI(t, []string{"skills", "install", "--target", "project"}, &out, &diagnostic)
	if code != 2 || !strings.Contains(diagnostic.String(), "roundfix: skills install failed: .claude/settings.json") {
		t.Fatal(code, &out, &diagnostic)
	}
	if _, err := os.Stat(filepath.Join(root, ".agents/skills/roundfix")); !os.IsNotExist(err) {
		t.Fatalf("installation wrote files: %v", err)
	}
}

func TestSkillsInstallAddsTheWriteGuardEntryAndKeepsAPersonsSettings(t *testing.T) {
	t.Parallel()
	_, root := withCLIWorkspace(t)
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", authoringCommandFixture)
	original := "{\n  \"permissions\": {\"allow\":[\"Read\"]},\n  \"hooks\": {\"Stop\": [{\"hooks\":[{\"type\":\"command\",\"command\":\"echo personal\"}]}]}\n}\n"
	writeAuthoringCommandFile(t, root, ".claude/settings.json", original)
	var out, diagnostic bytes.Buffer
	code := runCLI(t, []string{"skills", "install", "--target", "project"}, &out, &diagnostic)
	data, err := os.ReadFile(filepath.Join(root, ".claude/settings.json"))
	if code != 0 || err != nil || !strings.Contains(out.String(), "entry added") {
		t.Fatal(code, err, &out, &diagnostic)
	}
	for _, fragment := range []string{"\"permissions\": {\"allow\":[\"Read\"]}", "\"Stop\": [{\"hooks\":[{\"type\":\"command\",\"command\":\"echo personal\"}]}]"} {
		if !bytes.Contains(data, []byte(fragment)) {
			t.Fatalf("lost personal bytes: %s", data)
		}
	}
}

func TestBaselineUpdateReportsTheWriteGuardEntry(t *testing.T) {
	t.Parallel()
	_, root := withCLIWorkspace(t)
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", authoringCommandFixture)
	writeAuthoringCommandLock(t, root)
	var diagnostic bytes.Buffer
	result, err := runBaselineUpdateSkillsStageWith(t.Context(), baselineUpdateSkillsRequest{Repository: root}, authoringStageDependencies(t, root, &diagnostic))
	if err != nil {
		t.Fatal(err)
	}
	report := newBaselineUpdateResult()
	report.Skills = result
	for _, jsonOutput := range []bool{false, true} {
		var out bytes.Buffer
		if err := writeBaselineUpdateResult(report, jsonOutput, &out); err != nil {
			t.Fatal(err)
		}
		want := "Authoring Write Guard: .claude/settings.json created"
		if jsonOutput {
			want = "\"writeGuard\""
		}
		if !strings.Contains(out.String(), want) {
			t.Fatal(&out)
		}
	}
}
