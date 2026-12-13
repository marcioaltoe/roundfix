package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	roundskills "roundfix/skills"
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

func TestGuardSettingsRefusalStreams(t *testing.T) {
	t.Parallel()
	_, root := withCLIWorkspace(t)
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", authoringCommandFixture)
	writeAuthoringCommandFile(t, root, ".claude/settings.json", "{")
	var out, diagnostic bytes.Buffer
	code := runCLI(t, []string{"skills", "install", "--target", "project"}, &out, &diagnostic)
	want := "roundfix: skills install failed: .claude/settings.json settings are not strict JSON; fix the file, then run roundfix skills install --target project again\n"
	if code != 2 || out.String() != "" || diagnostic.String() != want {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), diagnostic.String())
	}
	if _, err := os.Stat(filepath.Join(root, ".agents/skills")); !os.IsNotExist(err) {
		t.Fatalf("preflight wrote skills: %v", err)
	}
	writeAuthoringCommandLock(t, root)
	out.Reset()
	diagnostic.Reset()
	stage, err := runBaselineUpdateSkillsStageWith(t.Context(), baselineUpdateSkillsRequest{Repository: root}, authoringStageDependencies(t, root, &diagnostic))
	var settingsErr *roundskills.WriteGuardError
	if !errors.As(err, &settingsErr) || diagnostic.Len() != 0 {
		t.Fatalf("stage error=%v stderr=%q", err, diagnostic.String())
	}
	result := newBaselineUpdateResult()
	result.Skills = stage
	code = writeBaselineUpdateFailure(result, err, "skills_failed", "roundfix skills install --target project", 1, false, &out, &diagnostic)
	message := "apply the Authoring Model Declaration: .claude/settings.json settings are not strict JSON; fix the file, then run roundfix skills install --target project again"
	expected := "Baseline update: failed\nCategory: skills_failed\nResult: " + message + "\nPrior catalog: unavailable\nFile changes: 0\nRetention evidence: 0\nDeclared decisions: 0\nSkills: failed\nSkills installed: 0\nSkills restored: 0\nSkills drifted: 0\nNext action: roundfix skills install --target project\n"
	if code != 1 || out.String() != expected || diagnostic.String() != want {
		t.Fatalf("baseline exit=%d stdout=%q stderr=%q", code, out.String(), diagnostic.String())
	}

}
