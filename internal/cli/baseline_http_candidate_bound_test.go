package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"roundfix/internal/baseline"
)

func newHTTPCandidateBoundRepository(t *testing.T) string {
	t.Helper()
	repo := newBaselineReleaseRepository(t, "standard-typescript-monorepo")
	args := []string{"baseline", "plan", "--repo", repo, "--profile", "standard-typescript-monorepo", "--format=json"}
	for _, decision := range baselineReleaseDecisionArgs("standard-typescript-monorepo", "greenfield") {
		args = append(args, "--decision", decision)
	}
	var out, diagnostic bytes.Buffer
	if code := RunContext(context.Background(), args, &out, &diagnostic); code != exitOK {
		t.Fatalf("adoption: %d %s %s", code, &out, &diagnostic)
	}
	plan, err := baseline.ParsePlanDocument(out.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := baseline.ApplyPlan(context.Background(), repo, plan, plan.PlanDigest); err != nil {
		t.Fatal(err)
	}
	commitBaselinePlanTestRepository(t, repo)
	gitReleasePlan(t, repo, "tag", "v0.4.0")
	writeBaselinePlanTestFile(t, repo, "release-fix.txt", "fix\n")
	gitReleasePlan(t, repo, "add", "release-fix.txt")
	commitReleasePlan(t, repo, "fix: exercise baseline check")
	writeBaselinePlanTestFile(t, repo, ".git/info/exclude", "packages/backend/src/bound-*.ts\n")
	for i := range 7 {
		writeBaselinePlanTestFile(t, repo, fmt.Sprintf("packages/backend/src/bound-%d.ts", i), "app.get('/bound', handler)\n"+strings.Repeat(" ", 330000-i*1000))
	}
	return repo
}

func TestBaselineUpdateGivesTheHTTPCandidateBoundNextAction(t *testing.T) {
	t.Parallel()
	repo := newHTTPCandidateBoundRepository(t)
	before := baselinePlanTestTree(t, repo)
	for _, format := range []string{"text", "json"} {
		var out, diagnostic bytes.Buffer
		code := RunContext(context.Background(), []string{"baseline", "update", "--repo", repo, "--format=" + format}, &out, &diagnostic)
		if code != exitPreflight || !strings.Contains(diagnostic.String(), "baseline update failed: collect bounded HTTP route candidates:") {
			t.Fatalf("%d %s %s", code, &out, &diagnostic)
		}
		for _, want := range []string{"packages/backend", "__tests__", "*.spec.*", "invalid"} {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("missing %q: %s", want, &out)
			}
		}
		if format == "json" {
			var result baselineUpdateResult
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.Category != "invalid" || !strings.HasPrefix(result.NextAction, "look at the files this refusal names:") {
				t.Fatalf("%+v", result)
			}
		}
	}
	if baselinePlanTestTree(t, repo) != before {
		t.Fatal("update changed repository")
	}
}

func TestBaselinePlanJSONGivesTheHTTPCandidateBoundNextAction(t *testing.T) {
	t.Parallel()
	repo := newHTTPCandidateBoundRepository(t)
	var out, diagnostic bytes.Buffer
	args := []string{"baseline", "plan", "--repo", repo, "--profile", "standard-typescript-monorepo", "--format=json"}
	for _, decision := range baselineReleaseDecisionArgs("standard-typescript-monorepo", "greenfield") {
		args = append(args, "--decision", decision)
	}
	code := RunContext(context.Background(), args, &out, &diagnostic)
	var result baseline.Result
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if code != exitPreflight || result.Category != "preflight" || !strings.Contains(result.NextAction, "*.spec.*") || !strings.Contains(diagnostic.String(), "baseline plan failed: collect bounded HTTP route candidates:") {
		t.Fatalf("%d %+v %s", code, result, &diagnostic)
	}
}

func TestReleasePlanBaselineCheckNamesTheHTTPCandidateBoundFiles(t *testing.T) {
	t.Parallel()
	repo := newHTTPCandidateBoundRepository(t)
	_, out, diagnostic := runReleasePlanCommandInRepo(t, repo)
	if diagnostic != "" {
		t.Fatal(diagnostic)
	}
	var line string
	for _, candidate := range strings.Split(out, "\n") {
		if strings.HasPrefix(candidate, "baseline:") {
			line = candidate
		}
	}
	for _, want := range []string{"collect bounded HTTP route candidates:", releasePlanCheckNextAction, "bound-0.ts", "bound-1.ts", "bound-2.ts", "bound-3.ts", "bound-4.ts"} {
		if !strings.Contains(line, want) {
			t.Fatalf("missing %q: %s", want, out)
		}
	}
}

func TestBaselineUpdateKeepsTheFixedNextActionForAnotherPlanError(t *testing.T) {
	t.Parallel()
	var out, diagnostic bytes.Buffer
	code := writeBaselineUpdateOperationFailure(baselineUpdateResult{}, fmt.Errorf("another plan error"), true, &out, &diagnostic)
	var result baselineUpdateResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if code != exitPreflight || result.NextAction != "repair the repository or manifest input and rerun roundfix baseline update" {
		t.Fatalf("%d %+v", code, result)
	}
}
