package cli

import (
	"bytes"
	"encoding/json"
	"reflect"
	"roundfix/internal/baseline"
	"strings"
	"testing"
)

func skillsListRun(t *testing.T, args ...string) string {
	t.Helper()
	setCommandEnvironmentForTest(t, t.TempDir(), t.TempDir())
	var out, err bytes.Buffer
	if code := runCLI(t, append([]string{"baseline", "skills", "list"}, args...), &out, &err); code != 0 || err.Len() != 0 {
		t.Fatalf("exit %d stderr %q", code, err.String())
	}
	return out.String()
}
func TestBaselineSkillsListTranscriptJSONForm(t *testing.T) {
	t.Parallel()
	out := skillsListRun(t, "--format", "json")
	if !strings.HasPrefix(out, "{\n  \"schema\": \""+baseline.RequiredSkillsListSchema+"\",\n  \"modules\": [\n    {\n      \"module\": \"autonomous-work\",") || !strings.HasSuffix(out, "  ]\n}\n") || !strings.Contains(out, "\"module\": \"external-triage\",\n      \"skills\": []") {
		t.Fatal(out)
	}
}
func TestBaselineSkillsListJSONEqualsTheCatalogList(t *testing.T) {
	t.Parallel()
	out := skillsListRun(t, "--format", "json")
	if out != skillsListRun(t, "--format", "json") {
		t.Fatal("unstable output")
	}
	var got baseline.RequiredSkillsList
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	c, err := baseline.LoadEmbeddedCatalog()
	if err != nil {
		t.Fatal(err)
	}
	want, err := c.RequiredSkillsList()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("catalog mismatch")
	}
}
func TestBaselineSkillsListTranscriptTextForm(t *testing.T) {
	t.Parallel()
	out := skillsListRun(t)
	c, err := baseline.LoadEmbeddedCatalog()
	if err != nil {
		t.Fatal(err)
	}
	list, err := c.RequiredSkillsList()
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	for _, m := range list.Modules {
		printBaselineProfileList(&want, m.Module, m.Skills)
	}
	if out != want.String() || !strings.Contains(out, "external-triage: none\n") {
		t.Fatal(out)
	}
}
func TestBaselineSkillsListTranscriptUnknownFormat(t *testing.T) {
	t.Parallel()
	setCommandEnvironmentForTest(t, t.TempDir(), t.TempDir())
	var out, err bytes.Buffer
	code := runCLI(t, []string{"baseline", "skills", "list", "--format", "xml"}, &out, &err)
	if code != 2 || out.Len() != 0 || err.String() != "roundfix: unsupported --format \"xml\"; use text or json\nRun 'roundfix baseline skills list --help' for usage.\n" {
		t.Fatalf("%d %q %q", code, out.String(), err.String())
	}
}
func TestBaselineSkillsListTranscriptHelp(t *testing.T) {
	t.Parallel()
	if out := skillsListRun(t, "--help"); !strings.HasPrefix(out, "Usage:\n  roundfix baseline skills list [--format <text|json>]\n") {
		t.Fatal(out)
	}
}
