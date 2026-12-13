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

func TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow(t *testing.T) {
	t.Parallel()
	home, root := withCLIWorkspace(t)
	recommendation := roundconfig.RecommendedAuthoringDeclaration()
	declared := "medium"
	if recommendation.PRD.ReasoningEffort == declared {
		declared = "high"
	}
	block := roundconfig.RecommendedAuthoringYAML()
	start := strings.Index(block, "      prd:\n")
	if start < 0 {
		t.Fatal("recommended declaration has no prd")
	}
	block = block[:start] + strings.Replace(block[start:], "reasoning_effort: "+recommendation.PRD.ReasoningEffort, "reasoning_effort: "+declared, 1)
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", block)
	installAuthoringReportFixture(t)
	writeAuthoringCommandFile(t, home, ".claude/settings.json", `{"autoCompactWindow":200000,"modelSettings":{"claude-opus-5-5":{"autoCompactWindow":500000}}}`)
	beforeHome, beforeRoot := snapshotDoctorPath(t, home), snapshotDoctorPath(t, root)
	settingsPath := filepath.Join(home, ".claude", "settings.json")
	beforeSettings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	code := runCLI(t, []string{"doctor"}, &out, &stderr)
	afterSettings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(beforeHome, snapshotDoctorPath(t, home)) || !reflect.DeepEqual(beforeRoot, snapshotDoctorPath(t, root)) || !bytes.Equal(beforeSettings, afterSettings) {
		t.Fatal("Doctor changed fixture bytes")
	}
	if code != 1 || stderr.Len() != 0 {
		t.Fatalf("exit=%d stderr=%s stdout=%s", code, &stderr, &out)
	}
	want := "claude-auto-compact: warn (claude-opus-5-5 500000, recommended 300000 or less; next: run /autocompact 300k in Claude on each model named)"
	lines := strings.Split(out.String(), "\n")
	found := false
	for i, line := range lines {
		if line == want {
			found = true
			if i < 2 || lines[i-1] != "authoring-write-guard: ok (.claude/settings.json holds the entry; it needs Claude Code 2.1.69 or newer)" || !strings.HasPrefix(lines[i-2], "authoring-models: warn (the installed files do not match the Authoring Model Declaration: ") || !strings.HasSuffix(lines[i-2], "; claude: prd.reasoning_effort "+declared+", recommended "+recommendation.PRD.ReasoningEffort+"; next: set skills.authoring in .roundfixrc.yml to the recommended values, then run roundfix skills install --target project)") {
				t.Fatalf("authoring transcript mismatch: %s", &out)
			}
		}
	}
	if !found {
		t.Fatalf("missing transcript line %q: %s", want, &out)
	}
}
