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

func TestBaselineSkillsListValidatesAllArguments(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		args       []string
		diagnostic string
	}{
		{"repo after help", []string{"--help", "--repo", "."}, `unexpected argument "--repo"`},
		{"invalid then valid format", []string{"--format", "xml", "--format", "json"}, `unsupported --format "xml"; use text or json`},
		{"flag before help", []string{"--unknown", "--help"}, `unexpected argument "--unknown"`},
		{"flag after help", []string{"--help", "--unknown"}, `unexpected argument "--unknown"`},
		{"operand before help", []string{"operand", "--help"}, `unexpected argument "operand"`},
		{"operand after help", []string{"--help", "operand"}, `unexpected argument "operand"`},
		{"invalid before help", []string{"--format", "xml", "--help"}, `unsupported --format "xml"; use text or json`},
		{"invalid after valid", []string{"--format", "json", "--format", "xml"}, `unsupported --format "xml"; use text or json`},
		{"missing value", []string{"--format"}, "--format requires a value"},
		{"missing value after help", []string{"--help", "--format"}, "--format requires a value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setCommandEnvironmentForTest(t, t.TempDir(), t.TempDir())
			var out, stderr bytes.Buffer
			code := runCLI(t, append([]string{"baseline", "skills", "list"}, tc.args...), &out, &stderr)
			want := "roundfix: " + tc.diagnostic + "\nRun 'roundfix baseline skills list --help' for usage.\n"
			if code != 2 || out.String() != "" || stderr.String() != want {
				t.Fatalf("exit=%d stdout=%q stderr=%q; want stderr=%q", code, out.String(), stderr.String(), want)
			}
		})
	}
	for _, help := range []string{"-h", "--help"} {
		t.Run(help, func(t *testing.T) {
			if got := skillsListRun(t, help); got != commandUsage("baseline skills list") {
				t.Fatal(got)
			}
		})
	}
	for _, formats := range [][]string{{"text", "json"}, {"json", "text"}} {
		t.Run(strings.Join(formats, " then "), func(t *testing.T) {
			got := skillsListRun(t, "--format", formats[0], "--format", formats[1])
			if want := skillsListRun(t, "--format", formats[1]); got != want {
				t.Fatalf("repeated formats differ: %q", got)
			}
		})
	}
}
