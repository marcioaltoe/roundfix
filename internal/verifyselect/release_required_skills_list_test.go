package verifyselect_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func requiredSkillsHarness(t *testing.T, script string) *releaseWorkflowHarness {
	t.Helper()
	h := newReleaseWorkflowHarness(t, releaseWorkflowCase{eventName: "push"})
	writeFile(t, h.root, "release-assets/roundfix-linux-amd64", "#!/bin/bash\n"+script)
	if err := os.Chmod(filepath.Join(h.root, "release-assets/roundfix-linux-amd64"), 0o755); err != nil {
		t.Fatal(err)
	}
	return h
}

func TestReleaseStagesTheRequiredSkillsListTheBinaryPrints(t *testing.T) {
	t.Parallel()
	const want = "{\n  \"modules\": []\n}\n"
	h := requiredSkillsHarness(t, "printf '%s\\n' \"$@\" > arguments\nprintf '{\\n  \"modules\": []\\n}\\n'\n")
	output, code := h.step(t, "Stage the Required Skills List")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, output)
	}
	if got := string(h.read(t, "release-assets/baseline-required-skills.json")); got != want {
		t.Fatalf("asset = %q, want %q", got, want)
	}
	if got := string(h.read(t, "arguments")); got != "baseline\nskills\nlist\n--format\njson\n" {
		t.Fatalf("arguments = %q", got)
	}
}

func TestReleaseFailsWhenTheBinaryCannotPrintTheRequiredSkillsList(t *testing.T) {
	t.Parallel()
	assertRequiredSkillsFailure(t, "printf 'partial output'\nexit 1\n")
}

func TestReleaseFailsWhenTheBinaryPrintsNoRequiredSkillsList(t *testing.T) {
	t.Parallel()
	assertRequiredSkillsFailure(t, "exit 0\n")
}

func assertRequiredSkillsFailure(t *testing.T, script string) {
	t.Helper()
	h := requiredSkillsHarness(t, script)
	if output, code := h.step(t, "Stage the Required Skills List"); code == 0 {
		t.Fatalf("step succeeded: %s", output)
	}
	if _, err := os.Stat(filepath.Join(h.root, "release-assets/baseline-required-skills.json")); !os.IsNotExist(err) {
		t.Fatalf("asset stat = %v, want absent", err)
	}
}

func TestTheReleaseRunsTheLinuxAmd64BinaryOnAnX64Runner(t *testing.T) {
	t.Parallel()
	workflow := readVerifyingWorkflow(t, filepath.Join(findRepositoryRoot(t), ".github/workflows/release.yml"))
	job := workflow.Jobs["release"]
	if job.Runner.Value != "ubuntu-latest" {
		t.Fatalf("runner = %q", job.Runner.Value)
	}
	for _, step := range job.Steps {
		if step.Name == "Stage the Required Skills List" {
			if step.If != "${{ github.event_name == 'push' }}" || !strings.Contains(step.Run, "./release-assets/roundfix-linux-amd64 baseline skills list --format json") {
				t.Fatalf("step = %+v", step)
			}
			return
		}
	}
	t.Fatal("missing staging step")
}
