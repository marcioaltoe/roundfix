package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"roundfix/internal/agent"
	"roundfix/internal/codex"
	roundconfig "roundfix/internal/config"
	"roundfix/internal/gittest"
	"roundfix/internal/store"
	"roundfix/skills"
)

const doctorReadyAdapterLine = "adapter: ok (claude: claude-agent-acp | codex: codex-acp)\n"

func TestResolveExternalSkillRequirementUnreadableManifest(t *testing.T) {
	t.Parallel()
	repoDir := t.TempDir()
	manifestPath := filepath.Join(repoDir, "docs", "agents", "setup-context.json")
	mustMkdir(t, filepath.Dir(manifestPath))
	mustWrite(t, manifestPath, "{")

	external, ok, err := resolveExternalSkillRequirement(repoDir)

	if err != nil {
		t.Fatalf("resolve external skill requirement: %v", err)
	}
	if ok || len(external) != 0 {
		t.Fatalf("unreadable Setup Manifest resolved external=%v ok=%t, want empty and false", external, ok)
	}
}

func TestRunDoctorDerivesExternalSkillRequirementFromSetupManifest(t *testing.T) {
	t.Parallel()
	ownedCount := len(skills.Names())
	goTUISkills := []string{
		"agentic-cli-design",
		"bubbletea",
		"golang-cli",
		"golang-concurrency",
		"golang-context",
		"golang-dependency-management",
		"golang-error-handling",
		"golang-lint",
		"golang-safety",
		"golang-structs-interfaces",
		"golang-testing",
		"tui-design",
	}
	tests := []struct {
		name             string
		modules          []string
		writeManifest    bool
		validateExternal func(*testing.T, []string)
		skillErr         error
		wantCode         int
		wantOutput       []string
		wantSkillCalls   int
	}{
		{
			name:          "TypeScript modules exclude Go and TUI skills",
			modules:       []string{"core", "typescript", "typescript"},
			writeManifest: true,
			validateExternal: func(t *testing.T, external []string) {
				t.Helper()
				if !sort.StringsAreSorted(external) {
					t.Fatalf("external skill requirement is not sorted: %v", external)
				}
				seen := make(map[string]struct{}, len(external))
				for _, name := range external {
					if _, duplicate := seen[name]; duplicate {
						t.Fatalf("external skill requirement contains duplicate %q: %v", name, external)
					}
					seen[name] = struct{}{}
					if strings.HasPrefix(name, "golang-") || name == "bubbletea" || name == "tui-design" {
						t.Fatalf("TypeScript Doctor requires Go or TUI skill %q: %v", name, external)
					}
				}
				if _, owned := seen["evidence-gate"]; owned {
					t.Fatalf("Doctor retained Roundfix-owned skill evidence-gate as external: %v", external)
				}
			},
			wantCode:       exitOK,
			wantOutput:     []string{"skills: ok", "Roundfix-owned", "external"},
			wantSkillCalls: 1,
		},
		{
			name:          "Go CLI and TUI modules retain their skills",
			modules:       []string{"go", "cli-surface", "tui-surface"},
			writeManifest: true,
			validateExternal: func(t *testing.T, external []string) {
				t.Helper()
				if !reflect.DeepEqual(external, goTUISkills) {
					t.Fatalf("Doctor external skill requirement = %v, want %v", external, goTUISkills)
				}
			},
			wantCode: exitOK,
			wantOutput: []string{fmt.Sprintf(
				"skills: ok (%d required: %d Roundfix-owned, %d external)",
				ownedCount+len(goTUISkills),
				ownedCount,
				len(goTUISkills),
			)},
			wantSkillCalls: 1,
		},
		{
			name:          "absent manifest requires Baseline adoption but no external skills",
			writeManifest: false,
			validateExternal: func(t *testing.T, external []string) {
				t.Helper()
				if len(external) != 0 {
					t.Fatalf("Doctor absent-manifest external requirement = %v, want empty", external)
				}
			},
			wantCode: exitRunFailed,
			wantOutput: []string{fmt.Sprintf(
				"skills: failed (%d required: %d Roundfix-owned, 0 external",
				ownedCount,
				ownedCount,
			),
				"Setup Manifest is absent or unreadable",
				"next: roundfix baseline",
			},
			wantSkillCalls: 1,
		},
		{
			name:          "checker error text cannot mask the zero external requirement",
			writeManifest: false,
			validateExternal: func(t *testing.T, external []string) {
				t.Helper()
				if len(external) != 0 {
					t.Fatalf("Doctor absent-manifest external requirement = %v, want empty", external)
				}
			},
			skillErr: errors.New("repository 0 external inspection failed"),
			wantCode: exitRunFailed,
			wantOutput: []string{
				"repository 0 external inspection failed",
				"Setup Manifest is absent or unreadable",
				"0 external required",
				"next: roundfix skills install --target project && roundfix baseline",
			},
			wantSkillCalls: 1,
		},
		{
			name:           "unknown module fails before repository readiness",
			modules:        []string{"unknown-module"},
			writeManifest:  true,
			wantCode:       exitRunFailed,
			wantOutput:     []string{"skills: failed", "unknown-module"},
			wantSkillCalls: 0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repoDir := t.TempDir()
			if test.writeManifest {
				writeDoctorSetupManifest(t, repoDir, test.modules)
			}
			checker := newDoctorFakeHealthChecker(
				CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
			)
			withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
				Config:  roundconfig.Builtin(),
				GitRoot: repoDir,
			}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
				return profileProofResult{}
			})
			skillCalls := 0
			updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
				dependencies.doctor.resolveExternal = resolveExternalSkillRequirement
				dependencies.doctor.checkSkills = func(_ context.Context, root string, external []string) (skills.RepositoryReadiness, error) {
					skillCalls++
					if root != repoDir {
						t.Fatalf("Doctor repository root = %q, want %q", root, repoDir)
					}
					if test.validateExternal != nil {
						test.validateExternal(t, external)
					}
					return skills.RepositoryReadiness{
						OwnedRequired:    len(skills.Names()),
						ExternalRequired: len(external),
					}, test.skillErr
				}
			})
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

			if code != test.wantCode {
				t.Fatalf("Doctor exit code = %d, want %d; stdout=%q stderr=%q", code, test.wantCode, stdout.String(), stderr.String())
			}
			for _, want := range test.wantOutput {
				if !strings.Contains(stdout.String(), want) {
					t.Fatalf("Doctor output missing %q: %q", want, stdout.String())
				}
			}
			if skillCalls != test.wantSkillCalls {
				t.Fatalf("repository readiness calls = %d, want %d", skillCalls, test.wantSkillCalls)
			}
			if stderr.Len() != 0 {
				t.Fatalf("Doctor stderr = %q, want empty", stderr.String())
			}
		})
	}
}

func TestRunDoctorProfileReadinessProvesEffectiveCategoriesAndReportsCounts(t *testing.T) {
	t.Parallel()
	profile, _ := roundconfig.RecommendedProfile(roundconfig.CategoryGeneral)
	frontend, _ := roundconfig.RecommendedProfile(roundconfig.CategoryFrontend)
	review, _ := roundconfig.RecommendedProfile(roundconfig.CategoryReview)

	tests := []struct {
		name       string
		checker    *doctorFakeHealthChecker
		wantCode   int
		wantStdout string
	}{
		{
			name: "all checks pass",
			checker: newDoctorFakeHealthChecker(
				CheckResult{Name: HealthCheckNode, Status: CheckStatusOK, Detail: "v25.6.1 >= " + setupNodeMinimumVersion},
				CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK, Detail: agent.MinimumACPXVersion + " >= " + agent.MinimumACPXVersion},
				CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK, Detail: "/home/roundfix/.local/bin/codex accepted"},
			),
			wantCode: exitOK,
			wantStdout: "node: ok (v25.6.1 >= " + setupNodeMinimumVersion + ")\n" +
				"acpx: ok (" + agent.MinimumACPXVersion + " >= " + agent.MinimumACPXVersion + ")\n" +
				doctorReadyAdapterLine +
				"profiles: ok (5 distinct tuples; 10 category references)\n" +
				doctorBuiltinRecommendationsLine() +
				"pre-pr-review: ok (provider=codex; source=default)\n" +
				doctorReadyReadinessLines +
				"skills: ok (39 required: 14 Roundfix-owned, 25 external)\n" +
				"claude-auto-compact: warn (opus not set; next: run /autocompact 300k in Claude on each model named)\n" +
				"baseline-rules: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"baseline-claude-link: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"baseline-export: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"baseline-docs: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"flow-permissions: skipped (no harness files in this repository)\n" +
				"residue: ok (no process residue found)\n" +
				"storage: ok (no Run Database)\n" +
				"codex: ok (/home/roundfix/.local/bin/codex accepted)\n",
		},
		{
			name: "quarantined codex fails with reinstall action",
			checker: newDoctorFakeHealthChecker(
				CheckResult{Name: HealthCheckNode, Status: CheckStatusOK, Detail: "v25.6.1 >= " + setupNodeMinimumVersion},
				CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK, Detail: agent.MinimumACPXVersion + " >= " + agent.MinimumACPXVersion},
				CheckResult{Name: HealthCheckCodex, Status: CheckStatusFailed, Detail: "/tmp/codex is quarantined", NextAction: codex.ReinstallNextAction},
			),
			wantCode: exitRunFailed,
			wantStdout: "node: ok (v25.6.1 >= " + setupNodeMinimumVersion + ")\n" +
				"acpx: ok (" + agent.MinimumACPXVersion + " >= " + agent.MinimumACPXVersion + ")\n" +
				doctorReadyAdapterLine +
				"profiles: ok (5 distinct tuples; 10 category references)\n" +
				doctorBuiltinRecommendationsLine() +
				"pre-pr-review: ok (provider=codex; source=default)\n" +
				doctorReadyReadinessLines +
				"skills: ok (39 required: 14 Roundfix-owned, 25 external)\n" +
				"claude-auto-compact: warn (opus not set; next: run /autocompact 300k in Claude on each model named)\n" +
				"baseline-rules: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"baseline-claude-link: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"baseline-export: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"baseline-docs: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"flow-permissions: skipped (no harness files in this repository)\n" +
				"residue: ok (no process residue found)\n" +
				"storage: ok (no Run Database)\n" +
				"codex: failed (/tmp/codex is quarantined; next: " + codex.ReinstallNextAction + ")\n",
		},
		{
			name: "codex not applicable does not fail",
			checker: newDoctorFakeHealthChecker(
				CheckResult{Name: HealthCheckNode, Status: CheckStatusOK, Detail: "v25.6.1 >= " + setupNodeMinimumVersion},
				CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK, Detail: agent.MinimumACPXVersion + " >= " + agent.MinimumACPXVersion},
				CheckResult{Name: HealthCheckCodex, Status: CheckStatusSkipped, Detail: "not-applicable on linux"},
			),
			wantCode: exitOK,
			wantStdout: "node: ok (v25.6.1 >= " + setupNodeMinimumVersion + ")\n" +
				"acpx: ok (" + agent.MinimumACPXVersion + " >= " + agent.MinimumACPXVersion + ")\n" +
				doctorReadyAdapterLine +
				"profiles: ok (5 distinct tuples; 10 category references)\n" +
				doctorBuiltinRecommendationsLine() +
				"pre-pr-review: ok (provider=codex; source=default)\n" +
				doctorReadyReadinessLines +
				"skills: ok (39 required: 14 Roundfix-owned, 25 external)\n" +
				"claude-auto-compact: warn (opus not set; next: run /autocompact 300k in Claude on each model named)\n" +
				"baseline-rules: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"baseline-claude-link: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"baseline-export: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"baseline-docs: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
				"flow-permissions: skipped (no harness files in this repository)\n" +
				"residue: ok (no process residue found)\n" +
				"storage: ok (no Run Database)\n" +
				"codex: skipped (not-applicable on linux)\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			homeDir, repoDir := withCLIWorkspace(t)
			runner := &profileReadinessExactRunner{}
			withAgentRunner(t, runner)
			withDoctorFakeDeps(t, tt.checker)
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

			if code != tt.wantCode {
				t.Fatalf("expected exit code %d, got %d", tt.wantCode, code)
			}
			if got := stdout.String(); got != tt.wantStdout {
				t.Fatalf("unexpected stdout:\n got: %q\nwant: %q", got, tt.wantStdout)
			}
			if stderr.Len() != 0 {
				t.Fatalf("expected no stderr, got %q", stderr.String())
			}
			if len(runner.exactRequests) != 5 {
				t.Fatalf("expected five distinct profile proofs, got %#v", runner.exactRequests)
			}
			wantModels := []string{profile.Preferred.Model, profile.Fallbacks[0].Model, frontend.Fallbacks[0].Model, review.Preferred.Model, review.Fallbacks[0].Model}
			for index, wantModel := range wantModels {
				if request := runner.exactRequests[index]; request.WorkDir != "/repo/project" || request.Runtime.Model != wantModel {
					t.Fatalf("profile proof %d = %#v, want model %q in repository", index, request, wantModel)
				}
			}
			if len(tt.checker.agentRequests) != 0 {
				t.Fatalf("Doctor must not run the legacy configured Agent probe, got %#v", tt.checker.agentRequests)
			}
			assertDoctorPathMissing(t, filepath.Join(homeDir, ".acpx"))
			assertDoctorPathMissing(t, filepath.Join(homeDir, ".roundfix"))
			assertDoctorPathMissing(t, filepath.Join(repoDir, ".roundfixrc.yml"))
		})
	}
}

func TestDoctorReportsPrePRReviewPolicy(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		provider   string
		source     string
		wantStatus CheckStatus
		wantDetail string
	}{
		{
			name:       "project choice",
			provider:   "coderabbit",
			source:     "project",
			wantStatus: CheckStatusOK,
			wantDetail: "provider=coderabbit; source=project",
		},
		{
			name:       "user choice",
			provider:   "claude",
			source:     "user",
			wantStatus: CheckStatusOK,
			wantDetail: "provider=claude; source=user",
		},
		{
			name:       "built-in default",
			provider:   "codex",
			source:     "default",
			wantStatus: CheckStatusOK,
			wantDetail: "provider=codex; source=default",
		},
		{
			name:       "disabled by project configuration",
			provider:   "none",
			source:     "project",
			wantStatus: CheckStatusSkipped,
			wantDetail: "review disabled by configuration; provider=none; source=project",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := roundconfig.Builtin()
			config.PrePRReview = roundconfig.PrePRReview{
				Provider: tt.provider,
				Source:   tt.source,
			}
			checker := newDoctorFakeHealthChecker(
				CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
			)
			withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
				Config:  config,
				GitRoot: "/repo/project",
			}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
				return profileProofResult{}
			})
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

			if code != exitOK {
				t.Fatalf("Doctor exit code = %d, want %d; stdout=%q stderr=%q", code, exitOK, stdout.String(), stderr.String())
			}
			wantLine := fmt.Sprintf("%s: %s (%s)\n", HealthCheckPrePRReview, tt.wantStatus, tt.wantDetail)
			if !strings.Contains(stdout.String(), wantLine) {
				t.Fatalf("Doctor output missing %q: %q", wantLine, stdout.String())
			}
			if checker.nodeCalls != 1 || checker.acpxCalls != 1 || checker.adapterCalls != 2 || checker.codexCalls != 1 || len(checker.agentRequests) != 0 {
				t.Fatalf(
					"Doctor provider-facing calls changed: node=%d acpx=%d adapter=%d codex=%d agent=%d",
					checker.nodeCalls,
					checker.acpxCalls,
					checker.adapterCalls,
					checker.codexCalls,
					len(checker.agentRequests),
				)
			}
			if stderr.Len() != 0 {
				t.Fatalf("Doctor stderr = %q, want empty", stderr.String())
			}
		})
	}
}

var doctorResidueTestNow = time.Date(2026, time.August, 14, 21, 0, 0, 0, time.UTC)

func TestDoctorReportsProcessResidueReported(t *testing.T) {
	t.Parallel()
	testDoctorReportsProcessResidueCase(t, doctorResidueTestCase{
		runs: []store.Run{doctorTerminalRun()},
		readLineage: func(_ context.Context, _ ProcessLineage) ([]store.OwnedProcess, error) {
			return []store.OwnedProcess{{
				PID:     5252,
				Started: doctorResidueTestNow.Add(-2*time.Hour - 3*time.Minute - 4*time.Second),
				CPUTime: 7*time.Minute + 8*time.Second,
				Command: "roundfix-owned-fixture",
			}}, nil
		},
		wantLine:       "residue: found (PID 5252; age 2h3m4s; CPU 7m8s; originating Run run-residue;",
		wantTableCalls: 1,
	})
}

func TestDoctorReportsProcessResidueExcludesLiveRun(t *testing.T) {
	t.Parallel()
	testDoctorReportsProcessResidueCase(t, doctorResidueTestCase{
		runs:           []store.Run{doctorLiveRun()},
		readLineage:    func(context.Context, ProcessLineage) ([]store.OwnedProcess, error) { return nil, nil },
		wantLine:       "residue: ok (no process residue found)",
		wantNoLine:     "run-live",
		wantTableCalls: 0,
	})
}

func TestDoctorReportsProcessResidueEmpty(t *testing.T) {
	t.Parallel()
	testDoctorReportsProcessResidueCase(t, doctorResidueTestCase{
		runs: []store.Run{doctorTerminalRun()},
		readLineage: func(context.Context, ProcessLineage) ([]store.OwnedProcess, error) {
			return nil, nil
		},
		wantLine:       "residue: ok (no process residue found)",
		wantTableCalls: 1,
	})
}

func TestDoctorReportsProcessResidueUnreadable(t *testing.T) {
	t.Parallel()
	testDoctorReportsProcessResidueCase(t, doctorResidueTestCase{
		runs: []store.Run{doctorTerminalRun()},
		readLineage: func(context.Context, ProcessLineage) ([]store.OwnedProcess, error) {
			return []store.OwnedProcess{{
				PID:     6262,
				Started: doctorResidueTestNow.Add(-time.Hour),
				CPUTime: time.Minute,
			}}, errors.New("permission denied reading process accounting")
		},
		wantLine:       "residue: partial (could not read process table for Run run-residue: permission denied reading process accounting)",
		wantAlsoLine:   "residue: found (PID 6262; age 1h0m0s; CPU 1m0s; originating Run run-residue;",
		wantNoLine:     "no process residue found",
		wantTableCalls: 1,
	})
}

func TestDoctorReportsNoResidueForAReusedOwnerPID(t *testing.T) {
	t.Parallel()
	testDoctorReportsProcessResidueCase(t, doctorResidueTestCase{
		runs: []store.Run{doctorTerminalRun()},
		readLineage: func(context.Context, ProcessLineage) ([]store.OwnedProcess, error) {
			return nil, fmt.Errorf("owner process 4242 failed step %q: %w", "prove owner process identity", store.ErrOwnerProcessIdentityMismatch)
		},
		wantLine:         "residue: ok (no process residue found)",
		wantNoLine:       "partial",
		wantResidueLines: []string{"residue: ok (no process residue found)"},
		wantTableCalls:   1,
	})
}

func TestDoctorKeepsPartialForAnUnreadableOwnerBesideAReusedOne(t *testing.T) {
	t.Parallel()
	reused := doctorTerminalRun()
	unreadable := doctorTerminalRun()
	unreadable.ID = "run-unreadable"
	pid := 4343
	unreadable.OwnerPID = &pid
	unreadable.OwnerIdentity = "test:unreadable-owner"
	readErr := fmt.Errorf("owner process 4343 failed step %q: %w", "prove owner process identity", store.ErrOwnerIdentityUnreadable)
	wantLine := fmt.Sprintf("residue: partial (could not read process table for Run %s: %v)", unreadable.ID, readErr)
	testDoctorReportsProcessResidueCase(t, doctorResidueTestCase{
		runs: []store.Run{reused, unreadable},
		readLineage: func(_ context.Context, lineage ProcessLineage) ([]store.OwnedProcess, error) {
			switch lineage.OwnerPID {
			case *reused.OwnerPID:
				return nil, fmt.Errorf("owner process 4242 failed step %q: %w", "prove owner process identity", store.ErrOwnerProcessIdentityMismatch)
			case *unreadable.OwnerPID:
				return nil, readErr
			default:
				t.Fatalf("unexpected lineage: %#v", lineage)
				return nil, nil
			}
		},
		wantLine:         wantLine,
		wantNoLine:       reused.ID,
		wantResidueLines: []string{wantLine},
		wantTableCalls:   2,
	})
}

func TestDoctorReportsProcessResidueDoesNotWriteRunRecord(t *testing.T) {
	t.Parallel()
	homeDir := t.TempDir()
	ctx := t.Context()
	writer, err := store.Open(ctx, homeDir)
	if err != nil {
		t.Fatalf("open Run Database fixture: %v", err)
	}
	_, err = writer.CreateRun(ctx, store.CreateRunRequest{
		Kind:        store.KindImplement,
		GitRoot:     filepath.Join(t.TempDir(), "repository"),
		LocalBranch: "feature/residue",
		SpecSlug:    "0103-a-suite-that-leaks-nothing",
	})
	if err != nil {
		t.Fatalf("create Run Database fixture: %v", err)
	}
	before, err := writer.ListRuns(ctx, store.ListRunsQuery{States: store.StatesAll})
	if err != nil {
		t.Fatalf("list Run records before Doctor: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close Run Database fixture: %v", err)
	}

	results := defaultDoctorResidueResults(ctx, homeDir)

	if len(results) != 1 || results[0].Status != CheckStatusOK || results[0].Detail != "no process residue found" {
		t.Fatalf("Doctor residue result = %#v, want explicit empty inventory", results)
	}
	reader, err := store.OpenReader(ctx, homeDir)
	if err != nil {
		t.Fatalf("open Run Database after Doctor: %v", err)
	}
	after, err := reader.ListRuns(ctx, store.ListRunsQuery{States: store.StatesAll})
	if err != nil {
		_ = reader.Close()
		t.Fatalf("list Run records after Doctor: %v", err)
	}
	if err := reader.Close(); err != nil {
		t.Fatalf("close Run Database reader: %v", err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("Doctor changed Run records:\nbefore=%#v\nafter=%#v", before, after)
	}
}

type doctorResidueTestCase struct {
	runs             []store.Run
	readLineage      func(context.Context, ProcessLineage) ([]store.OwnedProcess, error)
	wantLine         string
	wantAlsoLine     string
	wantNoLine       string
	wantResidueLines []string
	wantTableCalls   int
}

func testDoctorReportsProcessResidueCase(t *testing.T, test doctorResidueTestCase) {
	t.Helper()
	withCLIWorkspace(t)
	checker := newDoctorFakeHealthChecker(
		CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
	)
	withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
		Config:  roundconfig.Builtin(),
		GitRoot: "/repo/project",
		HomeDir: "/home/roundfix-test",
	}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
		return profileProofResult{}
	})
	runStore := &doctorResidueRunStore{runs: test.runs}
	processTable := &doctorResidueProcessTable{read: test.readLineage}
	results := doctorResidueResults(t.Context(), runStore, processTable, doctorResidueTestNow)
	updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
		dependencies.doctor.residue = func(context.Context, string) []CheckResult {
			return results
		}
	})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

	if code != exitOK {
		t.Fatalf("Doctor exit code = %d, want %d; stdout=%q stderr=%q", code, exitOK, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), test.wantLine) {
		t.Fatalf("Doctor output missing %q: %q", test.wantLine, stdout.String())
	}
	if test.wantAlsoLine != "" && !strings.Contains(stdout.String(), test.wantAlsoLine) {
		t.Fatalf("Doctor output missing %q: %q", test.wantAlsoLine, stdout.String())
	}
	if test.wantNoLine != "" && strings.Contains(stdout.String(), test.wantNoLine) {
		t.Fatalf("Doctor output unexpectedly contains %q: %q", test.wantNoLine, stdout.String())
	}
	if test.wantResidueLines != nil {
		var residueLines []string
		for line := range strings.SplitSeq(stdout.String(), "\n") {
			if strings.HasPrefix(line, "residue:") {
				residueLines = append(residueLines, line)
			}
		}
		if !reflect.DeepEqual(residueLines, test.wantResidueLines) {
			t.Fatalf("Doctor residue lines = %q, want %q", residueLines, test.wantResidueLines)
		}
	}
	if runStore.listCalls != 1 || runStore.query.States != store.StatesAll {
		t.Fatalf("Run Database reads = %d with query %#v, want one all-state read", runStore.listCalls, runStore.query)
	}
	if processTable.calls != test.wantTableCalls {
		t.Fatalf("process table reads = %d, want %d", processTable.calls, test.wantTableCalls)
	}
	if test.wantTableCalls == 1 {
		terminalRun := doctorTerminalRun()
		wantLineage := ProcessLineage{OwnerPID: *terminalRun.OwnerPID, OwnerIdentity: terminalRun.OwnerIdentity}
		if !reflect.DeepEqual(processTable.lineages, []ProcessLineage{wantLineage}) {
			t.Fatalf("process lineages = %#v, want %#v", processTable.lineages, []ProcessLineage{wantLineage})
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("Doctor stderr = %q, want empty", stderr.String())
	}
}

func doctorTerminalRun() store.Run {
	pid := 4242
	return store.Run{
		ID:            "run-residue",
		State:         store.StateClean,
		OwnerPID:      &pid,
		OwnerIdentity: "test:terminal-owner",
	}
}

func doctorLiveRun() store.Run {
	pid := 4343
	return store.Run{
		ID:            "run-live",
		State:         store.StateActive,
		OwnerPID:      &pid,
		OwnerIdentity: "test:live-owner",
	}
}

type doctorResidueRunStore struct {
	runs      []store.Run
	query     store.ListRunsQuery
	listCalls int
}

func (runStore *doctorResidueRunStore) ListRuns(_ context.Context, query store.ListRunsQuery) ([]store.Run, error) {
	runStore.listCalls++
	runStore.query = query
	return append([]store.Run(nil), runStore.runs...), nil
}

type doctorResidueProcessTable struct {
	read     func(context.Context, ProcessLineage) ([]store.OwnedProcess, error)
	lineages []ProcessLineage
	calls    int
}

func (table *doctorResidueProcessTable) ReadLineage(ctx context.Context, lineage ProcessLineage) ([]store.OwnedProcess, error) {
	table.calls++
	table.lineages = append(table.lineages, lineage)
	return table.read(ctx, lineage)
}

func TestRunDoctorAdapterReadinessReportsRequiredProfileRuntimes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		adapterResults map[string]CheckResult
		wantCode       int
		wantLine       string
	}{
		{
			name: "official adapters report package and version evidence",
			adapterResults: map[string]CheckResult{
				"claude": {
					Name:   HealthCheckAdapter,
					Status: CheckStatusOK,
					Detail: "command=\"npx -y " + agent.ClaudeAdapterPackage + "@" + agent.PinnedClaudeAdapterVersion + "\"; package=" + agent.ClaudeAdapterPackage + "; version=" + agent.PinnedClaudeAdapterVersion,
				},
				"codex": {
					Name:   HealthCheckAdapter,
					Status: CheckStatusOK,
					Detail: "command=\"npx -y " + agent.CodexAdapterPackage + "@" + agent.PinnedCodexAdapterVersion + "\"; package=" + agent.CodexAdapterPackage + "; version=" + agent.PinnedCodexAdapterVersion,
				},
			},
			wantCode: exitOK,
			wantLine: "adapter: ok (claude: command=\"npx -y " + agent.ClaudeAdapterPackage + "@" + agent.PinnedClaudeAdapterVersion + "\"; package=" + agent.ClaudeAdapterPackage + "; version=" + agent.PinnedClaudeAdapterVersion +
				" | codex: command=\"npx -y " + agent.CodexAdapterPackage + "@" + agent.PinnedCodexAdapterVersion + "\"; package=" + agent.CodexAdapterPackage + "; version=" + agent.PinnedCodexAdapterVersion + ")",
		},
		{
			name: "legacy claude fails without suppressing codex evidence",
			adapterResults: map[string]CheckResult{
				"claude": {
					Name:       HealthCheckAdapter,
					Status:     CheckStatusFailed,
					Detail:     "effective Claude Code adapter command \"claude-agent-acp\" reported legacy package @zed-industries/claude-agent-acp version 0.15.0",
					NextAction: agent.ClaudeAdapterInstallCommand(),
					Err: &agent.AdapterLineageError{
						Runtime:         "claude",
						Command:         "claude-agent-acp",
						Package:         "@zed-industries/claude-agent-acp",
						Version:         "0.15.0",
						RequiredPackage: agent.ClaudeAdapterPackage,
						RequiredVersion: agent.PinnedClaudeAdapterVersion,
						Install:         agent.ClaudeAdapterInstallCommand(),
					},
				},
				"codex": {
					Name:   HealthCheckAdapter,
					Status: CheckStatusOK,
					Detail: "command=\"codex-acp\"; package=" + agent.CodexAdapterPackage + "; version=" + agent.PinnedCodexAdapterVersion,
				},
			},
			wantCode: exitRunFailed,
			wantLine: "adapter: failed (claude: effective Claude Code adapter command \"claude-agent-acp\" reported legacy package @zed-industries/claude-agent-acp version 0.15.0; classification: " + agent.AdapterLineageUnknown +
				" | codex: command=\"codex-acp\"; package=" + agent.CodexAdapterPackage + "; version=" + agent.PinnedCodexAdapterVersion +
				"; next: " + agent.ClaudeAdapterInstallCommand() + ")",
		},
		{
			name: "multiple failures report every remediation",
			adapterResults: map[string]CheckResult{
				"claude": {
					Name:       HealthCheckAdapter,
					Status:     CheckStatusFailed,
					Detail:     "effective Claude Code adapter is stale",
					NextAction: agent.ClaudeAdapterInstallCommand(),
					Err: &agent.AdapterVersionError{
						Runtime:         "claude",
						Command:         "claude-agent-acp",
						Package:         agent.ClaudeAdapterPackage,
						FoundVersion:    "0.62.0",
						RequiredPackage: agent.ClaudeAdapterPackage,
						RequiredVersion: agent.PinnedClaudeAdapterVersion,
						Install:         agent.ClaudeAdapterInstallCommand(),
					},
				},
				"codex": {
					Name:       HealthCheckAdapter,
					Status:     CheckStatusFailed,
					Detail:     "effective Codex adapter is stale",
					NextAction: agent.CodexAdapterInstallCommand(),
					Err: &agent.AdapterVersionError{
						Runtime:         "codex",
						Command:         "codex-acp",
						Package:         agent.CodexAdapterPackage,
						FoundVersion:    "1.1.4",
						RequiredPackage: agent.CodexAdapterPackage,
						RequiredVersion: agent.PinnedCodexAdapterVersion,
						Install:         agent.CodexAdapterInstallCommand(),
					},
				},
			},
			wantCode: exitRunFailed,
			wantLine: "adapter: failed (claude: effective Claude Code adapter is stale; classification: " + agent.AdapterVersionUnsupported +
				" | codex: effective Codex adapter is stale; classification: " + agent.AdapterVersionUnsupported +
				"; next: " + agent.ClaudeAdapterInstallCommand() + " && " + agent.CodexAdapterInstallCommand() + ")",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checker := newDoctorFakeHealthChecker(
				CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
			)
			checker.adapterResults = test.adapterResults
			withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
				Config:  roundconfig.Builtin(),
				GitRoot: "/repo/project",
			}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
				return profileProofResult{}
			})
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

			if code != test.wantCode {
				t.Fatalf("exit code = %d, want %d; stdout=%q stderr=%q", code, test.wantCode, stdout.String(), stderr.String())
			}
			lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
			if len(lines) != 21 || lines[2] != test.wantLine {
				t.Fatalf("unexpected Doctor output lines:\n%q\nwant adapter line %q at index 2", lines, test.wantLine)
			}
			wantLineNames := []string{"node", "acpx", "adapter", "profiles", HealthCheckRecommendations, HealthCheckPrePRReview, HealthCheckGH, HealthCheckGit, HealthCheckRemote, HealthCheckToolchain, HealthCheckEnvironment, "skills", HealthCheckClaudeAutoCompact, HealthCheckBaselineRules, HealthCheckClaudeLink, HealthCheckBaselineExport, HealthCheckBaselineDocs, HealthCheckFlowPermissions, "residue", "storage", "codex"}
			for index, name := range wantLineNames {
				if !strings.HasPrefix(lines[index], name+": ") {
					t.Fatalf("Doctor line %d = %q, want %q check", index, lines[index], name)
				}
			}
			wantRuntimeIDs := []string{"claude", "codex"}
			gotRuntimeIDs := make([]string, 0, len(checker.adapterRuntimes))
			for _, runtime := range checker.adapterRuntimes {
				gotRuntimeIDs = append(gotRuntimeIDs, runtime.ID)
			}
			if !reflect.DeepEqual(gotRuntimeIDs, wantRuntimeIDs) {
				t.Fatalf("adapter runtime order = %v, want %v", gotRuntimeIDs, wantRuntimeIDs)
			}
			if stderr.Len() != 0 {
				t.Fatalf("expected no stderr, got %q", stderr.String())
			}
		})
	}
}

func TestDoctorAdapterCheckAggregatesEveryFailure(t *testing.T) {
	t.Parallel()
	claudeFailure := errors.New("claude adapter failed")
	codexFailure := errors.New("codex adapter failed")
	checker := newDoctorFakeHealthChecker(CheckResult{}, CheckResult{}, CheckResult{})
	checker.adapterResults = map[string]CheckResult{
		"claude": {
			Name:       HealthCheckAdapter,
			Status:     CheckStatusFailed,
			NextAction: agent.ClaudeAdapterInstallCommand(),
			Err:        claudeFailure,
		},
		"codex": {
			Name:       HealthCheckAdapter,
			Status:     CheckStatusFailed,
			NextAction: agent.CodexAdapterInstallCommand(),
			Err:        codexFailure,
		},
	}

	result := doctorAdapterCheck(context.Background(), checker, []agent.RuntimeSpec{{ID: "claude"}, {ID: "codex"}}, nil)

	if result.Status != CheckStatusFailed {
		t.Fatalf("status = %q, want %q", result.Status, CheckStatusFailed)
	}
	wantAction := agent.ClaudeAdapterInstallCommand() + " && " + agent.CodexAdapterInstallCommand()
	if result.NextAction != wantAction {
		t.Fatalf("next action = %q, want %q", result.NextAction, wantAction)
	}
	if !errors.Is(result.Err, claudeFailure) || !errors.Is(result.Err, codexFailure) {
		t.Fatalf("aggregate error = %v, want both runtime failures", result.Err)
	}
}

func TestRunDoctorAdapterReadinessIncludesFallbackOnlyRuntime(t *testing.T) {
	t.Parallel()
	config := roundconfig.Builtin()
	general := config.Profiles[roundconfig.CategoryGeneral]
	general.Profile.Fallbacks = append(general.Profile.Fallbacks, roundconfig.AgentSelection{
		Runtime:         "opencode",
		Model:           "fallback-only",
		ReasoningEffort: "high",
	})
	config.Profiles[roundconfig.CategoryGeneral] = general

	checker := newDoctorFakeHealthChecker(
		CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
	)
	checker.adapterResults = map[string]CheckResult{
		"claude":   {Name: HealthCheckAdapter, Status: CheckStatusOK, Detail: "claude-agent-acp"},
		"codex":    {Name: HealthCheckAdapter, Status: CheckStatusOK, Detail: "codex-acp"},
		"opencode": {Name: HealthCheckAdapter, Status: CheckStatusOK, Detail: "opencode acp"},
	}
	withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
		Config:  config,
		GitRoot: "/repo/project",
	}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
		return profileProofResult{}
	})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

	if code != exitOK {
		t.Fatalf("exit code = %d, want %d; stdout=%q stderr=%q", code, exitOK, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "adapter: ok (claude: claude-agent-acp | codex: codex-acp | opencode: opencode acp)") {
		t.Fatalf("Doctor output missing fallback-only runtime evidence: %q", stdout.String())
	}
	wantRuntimeIDs := []string{"claude", "codex", "opencode"}
	gotRuntimeIDs := make([]string, 0, len(checker.adapterRuntimes))
	for _, runtime := range checker.adapterRuntimes {
		gotRuntimeIDs = append(gotRuntimeIDs, runtime.ID)
	}
	if !reflect.DeepEqual(gotRuntimeIDs, wantRuntimeIDs) {
		t.Fatalf("adapter runtime order = %v, want %v", gotRuntimeIDs, wantRuntimeIDs)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no stderr, got %q", stderr.String())
	}
}

func TestRunDoctorProfileReadinessReportsLegacyAdapterThroughEffectiveProfile(t *testing.T) {
	t.Parallel()
	for _, failure := range []struct {
		name       string
		index      int
		references string
	}{
		{"implementation", 0, "affected categories: general preferred source=built-in, backend preferred source=built-in, qa preferred source=built-in"},
		{"review fallback is the fifth tuple", 4, "affected categories: review fallback[1] source=built-in"},
	} {
		t.Run(failure.name, func(t *testing.T) {
			config := roundconfig.Builtin()
			general, _ := roundconfig.RecommendedProfile(roundconfig.CategoryGeneral)
			frontend, _ := roundconfig.RecommendedProfile(roundconfig.CategoryFrontend)
			config.Defaults.Agent = "codex"
			config.Runtimes.Codex.Model = "legacy-model-default"
			proofs, err := buildProfileProofReports(config, roundconfig.RequiredWorkCategories())
			if err != nil {
				t.Fatalf("build profile proof reports: %v", err)
			}
			legacy := &agent.AdapterLineageError{
				Command: "codex-acp",
				Package: "@zed-industries/codex-acp",
				Version: "0.16.0",
			}
			applyProfileProofFailure(&proofs[failure.index], legacy)
			readiness := profileProofResult{Proofs: proofs, Err: profileProofError{
				Selection:      proofs[failure.index].Selection,
				References:     proofs[failure.index].References,
				Classification: proofs[failure.index].Classification,
				NextAction:     proofs[failure.index].NextAction,
				Err:            legacy,
			}}
			checker := newDoctorFakeHealthChecker(
				CheckResult{Name: HealthCheckNode, Status: CheckStatusOK, Detail: "v25.6.1 >= " + setupNodeMinimumVersion},
				CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK, Detail: agent.MinimumACPXVersion + " >= " + agent.MinimumACPXVersion},
				CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK, Detail: "/home/roundfix/.local/bin/codex accepted"},
			)
			checker.adapterResults = map[string]CheckResult{
				"claude": {
					Name:   HealthCheckAdapter,
					Status: CheckStatusOK,
					Detail: "claude-agent-acp",
				},
				"codex": {
					Name:   HealthCheckAdapter,
					Status: CheckStatusOK,
					Detail: "command=\"codex-acp\"; package=@zed-industries/codex-acp; version=0.16.0",
				},
			}
			withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
				Config:  config,
				GitRoot: "/repo/project",
				HomeDir: "/home/roundfix-test",
			}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
				return readiness
			})
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

			if code != exitRunFailed {
				t.Fatalf("expected doctor adapter failure exit %d, got %d", exitRunFailed, code)
			}
			for _, want := range []string{
				"adapter: ok (claude: claude-agent-acp | codex: command=\"codex-acp\"; package=@zed-industries/codex-acp; version=0.16.0)",
				"profiles: failed",
				fmt.Sprintf(`runtime=%q, model=%q, reasoning_effort=%q`, proofs[failure.index].Selection.Runtime, proofs[failure.index].Selection.Model, proofs[failure.index].Selection.ReasoningEffort),
				failure.references,
				"classification: adapter_lineage_unknown",
				"adapter evidence: command=\"codex-acp\", version=\"0.16.0\"",
				"next: run `" + agent.CodexAdapterInstallCommand() + "`",
			} {
				if !strings.Contains(stdout.String(), want) {
					t.Fatalf("expected stdout to contain %q, got %q", want, stdout.String())
				}
			}
			if strings.Contains(stdout.String(), "legacy-model-default") || strings.Contains(stdout.String(), "model:") || strings.Contains(stdout.String(), "agent:") {
				t.Fatalf("Doctor reported legacy configured-runtime readiness: %q", stdout.String())
			}
			if len(checker.adapterRuntimes) != 2 ||
				checker.adapterRuntimes[0].ID != "claude" || checker.adapterRuntimes[0].Model != frontend.Preferred.Model || checker.adapterRuntimes[0].ReasoningEffort != frontend.Preferred.ReasoningEffort ||
				checker.adapterRuntimes[1].ID != "codex" || checker.adapterRuntimes[1].Model != general.Preferred.Model || checker.adapterRuntimes[1].ReasoningEffort != general.Preferred.ReasoningEffort {
				t.Fatalf("adapter checks did not use the effective required profiles in runtime order: %#v", checker.adapterRuntimes)
			}
			if stderr.Len() != 0 {
				t.Fatalf("expected no stderr, got %q", stderr.String())
			}
		})
	}
}

func TestRunDoctorProfileReadinessMatchesProfilesValidateFailureEvidence(t *testing.T) {
	t.Parallel()
	_, repoDir := withCLIWorkspace(t)
	mustWrite(t, filepath.Join(repoDir, ".roundfixrc.yml"), `
profiles:
  backend:
    preferred:
      runtime: codex
      model: broken-backend
      reasoning_effort: high
    fallbacks:
      - runtime: claude
        model: backup-backend
        reasoning_effort: medium
`)
	failure := &agent.SelectionUnsupportedError{
		Kind:                agent.SelectionReasoningControlNotAdvertised,
		Runtime:             "codex",
		Model:               "broken-backend",
		ReasoningEffort:     "high",
		AdvertisedModels:    []string{"broken-backend", "gpt-5.5"},
		AdvertisedReasoning: []string{"low", "medium"},
	}
	runner := &profileReadinessExactRunner{prove: func(req agent.ProbeRequest) (agent.SelectionProof, error) {
		if req.Runtime.Model == "broken-backend" {
			return agent.SelectionProof{}, failure
		}
		return agent.SelectionProof{}, nil
	}}
	withAgentRunner(t, runner)
	var validateStdout bytes.Buffer
	var validateStderr bytes.Buffer
	validateCode := runCLI(t, []string{"profiles", "validate", "--category", "backend", "--json"}, &validateStdout, &validateStderr)
	if validateCode != exitPreflight {
		t.Fatalf("profiles validate exit = %d, want %d", validateCode, exitPreflight)
	}

	checker := newDoctorFakeHealthChecker(
		CheckResult{Name: HealthCheckNode, Status: CheckStatusOK, Detail: "v25.6.1 >= " + setupNodeMinimumVersion},
		CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK, Detail: agent.MinimumACPXVersion + " >= " + agent.MinimumACPXVersion},
		CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK, Detail: "/home/roundfix/.local/bin/codex accepted"},
	)
	withDoctorLiveDeps(t, checker)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

	if code != exitRunFailed {
		t.Fatalf("expected doctor selection failure exit %d, got %d", exitRunFailed, code)
	}
	for _, evidence := range []struct {
		doctor   string
		validate string
	}{
		{`runtime="codex", model="broken-backend", reasoning_effort="high"`, `runtime "codex", model "broken-backend", reasoning_effort "high"`},
		{"affected categories: backend preferred source=project", "affected categories: backend preferred source=project"},
		{"classification: reasoning_control_not_advertised", "classification: reasoning_control_not_advertised"},
		{"advertised_models=broken-backend,gpt-5.5", "advertised Agent Models: broken-backend, gpt-5.5"},
		{"advertised_reasoning=low,medium", "advertised reasoning efforts: low, medium"},
		{"roundfix profiles configure --scope user|project", "roundfix profiles configure --scope user|project"},
	} {
		if !strings.Contains(stdout.String(), evidence.doctor) {
			t.Fatalf("Doctor output missing shared failure evidence %q: %q", evidence.doctor, stdout.String())
		}
		if !strings.Contains(validateStderr.String(), evidence.validate) {
			t.Fatalf("profiles validate output missing shared failure evidence %q: %q", evidence.validate, validateStderr.String())
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no stderr, got %q", stderr.String())
	}
}

func TestRunDoctorContinuesChecksAfterProfileReadinessFailure(t *testing.T) {
	t.Parallel()
	checker := newDoctorFakeHealthChecker(
		CheckResult{Name: HealthCheckNode, Status: CheckStatusOK, Detail: "v25.6.1 >= " + setupNodeMinimumVersion},
		CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK, Detail: agent.MinimumACPXVersion + " >= " + agent.MinimumACPXVersion},
		CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK, Detail: "/home/roundfix/.local/bin/codex accepted"},
	)
	proofCalls := 0
	withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
		Config:  roundconfig.Builtin(),
		GitRoot: "/repo/project",
		HomeDir: "/home/roundfix-test",
	}, func(_ context.Context, _ roundconfig.Config, categories []roundconfig.WorkCategory, workDir string) profileProofResult {
		proofCalls++
		if got := formatWorkCategories(categories); got != "general, backend, frontend, qa, review" || workDir != "/repo/project" {
			t.Fatalf("profile readiness input categories=%q workDir=%q", got, workDir)
		}
		return profileProofResult{Err: errors.New("profile proof unavailable")}
	})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

	if code != exitRunFailed {
		t.Fatalf("expected rejected model exit %d, got %d", exitRunFailed, code)
	}
	if proofCalls != 1 || checker.nodeCalls != 1 || checker.acpxCalls != 1 || checker.adapterCalls != 2 || checker.codexCalls != 1 {
		t.Fatalf("independent check calls profile=%d node=%d acpx=%d adapter=%d codex=%d", proofCalls, checker.nodeCalls, checker.acpxCalls, checker.adapterCalls, checker.codexCalls)
	}
	output := stdout.String()
	for _, want := range []string{"node: ok", "acpx: ok", "adapter: ok", "profiles: failed (profile proof unavailable)", "codex: ok"} {
		if !strings.Contains(output, want) {
			t.Fatalf("Doctor output missing %q after profile failure: %q", want, output)
		}
	}
	if strings.Index(output, "\nprofiles:") > strings.Index(output, "\ncodex:") {
		t.Fatalf("profile readiness must precede Codex so Repository Skill Set readiness can be inserted after it: %q", output)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no stderr, got %q", stderr.String())
	}
}

func TestRunDoctorRepositorySkillReadiness(t *testing.T) {
	t.Parallel()
	ownedCommand := "roundfix skills install --target project"
	genericExternalCommand := "bunx skills experimental_install && bunx skills update -p -y"
	installAgenticCLIDesign := "bunx skills add marcioaltoe/skills@agentic-cli-design"
	installGolangTesting := "bunx skills add marcioaltoe/skills@golang-testing"
	installTestingBoss := "bunx skills add marcioaltoe/skills@testing-boss"
	tests := []struct {
		name      string
		readiness skills.RepositoryReadiness
		err       error
		wantCode  int
		wantLine  string
	}{
		{
			name: "ready",
			readiness: skills.RepositoryReadiness{
				OwnedRequired:    14,
				ExternalRequired: 25,
			},
			wantCode: exitOK,
			wantLine: "skills: ok (39 required: 14 Roundfix-owned, 25 external)",
		},
		{
			name: "owned failure",
			readiness: skills.RepositoryReadiness{
				OwnedRequired: 14,
				MissingOwned:  []string{"write-prd"},
				Owned: []skills.OwnedSkillReadiness{{
					Skill: "roundfix", Minimum: "1.2.3", Found: "1.2.2", State: skills.ReadinessBelow,
				}},
			},
			wantCode: exitRunFailed,
			wantLine: "skills: failed (missing: write-prd; below minimum: skill \"roundfix\" requires 1.2.3, found 1.2.2; next: " +
				ownedCommand + ")",
		},
		{
			name: "single external gap uses skill-scoped remediation",
			readiness: skills.RepositoryReadiness{
				ExternalRequired: 25,
				MissingExternal:  []string{"testing-boss"},
			},
			wantCode: exitRunFailed,
			wantLine: "skills: failed (missing: testing-boss; next: " +
				installTestingBoss + ")",
		},
		{
			name: "several external gaps each use skill-scoped remediation",
			readiness: skills.RepositoryReadiness{
				ExternalRequired: 25,
				MissingExternal:  []string{"testing-boss", "agentic-cli-design", "golang-testing"},
			},
			wantCode: exitRunFailed,
			wantLine: "skills: failed (missing: agentic-cli-design, golang-testing, testing-boss; next: " +
				installAgenticCLIDesign + " && " + installGolangTesting + " && " + installTestingBoss + ")",
		},
		{
			name: "mixed failure is sorted with ordered remediation",
			readiness: skills.RepositoryReadiness{
				OwnedRequired:    14,
				ExternalRequired: 25,
				MissingOwned:     []string{"write-prd"},
				MissingExternal:  []string{"agentic-cli-design"},
				Owned: []skills.OwnedSkillReadiness{{
					Skill: "roundfix", Minimum: "1.2.3", Found: "1.2.2", State: skills.ReadinessBelow,
				}},
			},
			wantCode: exitRunFailed,
			wantLine: "skills: failed (missing: agentic-cli-design, write-prd; below minimum: skill \"roundfix\" requires 1.2.3, found 1.2.2; next: " +
				ownedCommand + " && " + installAgenticCLIDesign + ")",
		},
		{
			name: "symlinked lock keeps external remediation",
			err: &skills.RepositoryReadinessError{
				Ownership: skills.RepositoryOwnershipExternal,
				Operation: "inspect skills lock",
				Path:      "/repo/project/skills-lock.json",
				Err:       errors.New("path must be a regular file"),
			},
			wantCode: exitRunFailed,
			wantLine: "skills: failed (inspect skills lock \"/repo/project/skills-lock.json\": path must be a regular file; next: " +
				genericExternalCommand + ")",
		},
		{
			name:     "unclassified checker error",
			err:      errors.New("repository skill check failed"),
			wantCode: exitRunFailed,
			wantLine: "skills: failed (repository skill check failed; next: " +
				ownedCommand + " && " + genericExternalCommand + ")",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var calls []string
			recordCall := func(name string) {
				calls = append(calls, name)
			}
			checker := newDoctorFakeHealthChecker(
				CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
			)
			checker.recordCall = recordCall
			withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
				Config:  roundconfig.Builtin(),
				GitRoot: "  /repo/project\n",
			}, func(_ context.Context, _ roundconfig.Config, _ []roundconfig.WorkCategory, workDir string) profileProofResult {
				recordCall(HealthCheckProfiles)
				if workDir != "/repo/project" {
					t.Fatalf("profile readiness work directory = %q, want trimmed Git root", workDir)
				}
				return profileProofResult{}
			})
			skillCalls := 0
			updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
				dependencies.doctor.checkSkills = func(_ context.Context, root string, _ []string) (skills.RepositoryReadiness, error) {
					skillCalls++
					recordCall(HealthCheckSkills)
					if root != "/repo/project" {
						t.Fatalf("skill readiness root = %q, want /repo/project", root)
					}
					return test.readiness, test.err
				}
			})
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

			if code != test.wantCode {
				t.Fatalf("exit code = %d, want %d; stderr=%q", code, test.wantCode, stderr.String())
			}
			lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
			if len(lines) != 21 || lines[11] != test.wantLine {
				t.Fatalf("unexpected Doctor output lines:\n%q\nwant skills line %q at index 11", lines, test.wantLine)
			}
			if skillCalls != 1 || checker.nodeCalls != 1 || checker.acpxCalls != 1 || checker.adapterCalls != 2 || checker.codexCalls != 1 {
				t.Fatalf("independent check calls skills=%d node=%d acpx=%d adapter=%d codex=%d",
					skillCalls, checker.nodeCalls, checker.acpxCalls, checker.adapterCalls, checker.codexCalls)
			}
			wantCalls := []string{
				HealthCheckNode,
				HealthCheckACPX,
				HealthCheckAdapter,
				HealthCheckAdapter,
				HealthCheckProfiles,
				HealthCheckSkills,
				HealthCheckCodex,
			}
			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("check order = %v, want %v", calls, wantCalls)
			}
			if stderr.Len() != 0 {
				t.Fatalf("expected no stderr, got %q", stderr.String())
			}
		})
	}
}

func TestDoctorAndSkillsCheckReportSharedOwnedSkillReadiness(t *testing.T) {
	t.Parallel()

	const (
		skill   = "roundfix"
		minimum = "1.2.3"
	)
	tests := []struct {
		name            string
		found           string
		state           skills.ReadinessState
		wantCode        int
		wantDoctorState string
		wantCheckState  string
	}{
		{
			name:            "satisfies",
			found:           "1.3.0",
			state:           skills.ReadinessSatisfies,
			wantCode:        exitOK,
			wantDoctorState: "skills: ok",
			wantCheckState:  "Roundfix skill check passed",
		},
		{
			name:            "below",
			found:           "1.2.2",
			state:           skills.ReadinessBelow,
			wantCode:        exitRunFailed,
			wantDoctorState: "skills: failed",
			wantCheckState:  "Roundfix skill check failed",
		},
		{
			name:            "unversioned",
			state:           skills.ReadinessUnversioned,
			wantCode:        exitOK,
			wantDoctorState: "skills: unversioned",
			wantCheckState:  "Roundfix skill check unversioned",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setCommandWorkDirForTest(t, t.TempDir())
			readiness := skills.OwnedSkillReadiness{
				Skill:   skill,
				Minimum: minimum,
				Found:   test.found,
				Source:  "/repo/project/.agents/skills/roundfix/SKILL.md",
				State:   test.state,
			}
			checker := newDoctorFakeHealthChecker(
				CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
				CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
			)
			withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
				Config:  roundconfig.Builtin(),
				GitRoot: "/repo/project",
			}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
				return profileProofResult{}
			})
			updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
				dependencies.checkOwnedSkills = func() skills.BundleReadiness {
					bundle := skills.BundleReadiness{Owned: []skills.OwnedSkillReadiness{readiness}}
					if readiness.State == skills.ReadinessBelow {
						bundle.Diagnostics = []skills.Diagnostic{{
							Path: readiness.Source, Message: readiness.Diagnostic(),
						}}
					}
					return bundle
				}
				dependencies.doctor.resolveExternal = func(string) ([]string, bool, error) {
					return nil, true, nil
				}
				dependencies.doctor.checkSkills = func(context.Context, string, []string) (skills.RepositoryReadiness, error) {
					return skills.RepositoryReadiness{
						OwnedRequired: 1,
						Owned:         []skills.OwnedSkillReadiness{readiness},
					}, nil
				}
			})

			var checkStdout bytes.Buffer
			var checkStderr bytes.Buffer
			checkCode := runCLI(t, []string{"skills", "check"}, &checkStdout, &checkStderr)
			if checkCode != test.wantCode {
				t.Fatalf("skills check exit = %d, want %d; stdout=%q stderr=%q", checkCode, test.wantCode, checkStdout.String(), checkStderr.String())
			}
			checkOutput := checkStdout.String() + checkStderr.String()
			if !strings.Contains(checkOutput, test.wantCheckState) {
				t.Fatalf("skills check output = %q, want state %q", checkOutput, test.wantCheckState)
			}

			var doctorStdout bytes.Buffer
			var doctorStderr bytes.Buffer
			doctorCode := runCLI(t, []string{"doctor"}, &doctorStdout, &doctorStderr)
			if doctorCode != test.wantCode {
				t.Fatalf("Doctor exit = %d, want %d; stdout=%q stderr=%q", doctorCode, test.wantCode, doctorStdout.String(), doctorStderr.String())
			}
			if !strings.Contains(doctorStdout.String(), test.wantDoctorState) {
				t.Fatalf("Doctor output = %q, want state %q", doctorStdout.String(), test.wantDoctorState)
			}
			if test.state == skills.ReadinessUnversioned {
				for surface, output := range map[string]string{
					"Doctor":       doctorStdout.String(),
					"skills check": checkOutput,
				} {
					if !strings.Contains(output, skill) {
						t.Errorf("%s output %q does not list unversioned skill %q", surface, output, skill)
					}
				}
			}

			if test.state == skills.ReadinessBelow {
				for surface, output := range map[string]string{
					"Doctor":       doctorStdout.String(),
					"skills check": checkOutput,
				} {
					for _, fact := range []string{skill, minimum, test.found, ownedSkillsNextAction} {
						if !strings.Contains(output, fact) {
							t.Errorf("%s output %q does not name below-minimum fact %q", surface, output, fact)
						}
					}
				}
			}
		})
	}
}

func TestRunDoctorPassesCommandContextToRepositorySkillReadiness(t *testing.T) {
	t.Parallel()
	type contextKey struct{}
	const marker = "doctor-command"

	checker := newDoctorFakeHealthChecker(
		CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
	)
	withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
		Config:  roundconfig.Builtin(),
		GitRoot: "/repo/project",
	}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
		return profileProofResult{}
	})
	updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
		dependencies.doctor.checkSkills = func(ctx context.Context, root string, _ []string) (skills.RepositoryReadiness, error) {
			if got := ctx.Value(contextKey{}); got != marker {
				t.Fatalf("repository checker context marker = %v, want %q", got, marker)
			}
			if root != "/repo/project" {
				t.Fatalf("repository checker root = %q, want /repo/project", root)
			}
			return skills.RepositoryReadiness{
				OwnedRequired:    14,
				ExternalRequired: 25,
			}, nil
		}
	})
	commandContext := context.WithValue(t.Context(), contextKey{}, marker)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := runDoctorCommand(commandContext, nil, &stdout, &stderr, commandEnvironmentForTest(t))

	if code != exitOK {
		t.Fatalf("exit code = %d, want %d; stdout=%q stderr=%q", code, exitOK, stdout.String(), stderr.String())
	}
}

func TestRunDoctorMissingRepositoryRoot(t *testing.T) {
	t.Parallel()
	processDir := t.TempDir()
	setCommandWorkDirForTest(t, processDir)
	var calls []string
	recordCall := func(name string) {
		calls = append(calls, name)
	}
	checker := newDoctorFakeHealthChecker(
		CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
	)
	checker.recordCall = recordCall
	withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
		Config: roundconfig.Builtin(),
	}, func(_ context.Context, _ roundconfig.Config, _ []roundconfig.WorkCategory, workDir string) profileProofResult {
		recordCall(HealthCheckProfiles)
		if workDir != processDir {
			t.Fatalf("profile readiness work directory = %q, want process working directory %q", workDir, processDir)
		}
		return profileProofResult{}
	})
	skillCalls := 0
	updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
		dependencies.doctor.checkSkills = func(_ context.Context, root string, _ []string) (skills.RepositoryReadiness, error) {
			skillCalls++
			return skills.RepositoryReadiness{}, fmt.Errorf("unexpected repository check for %q", root)
		}
	})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

	if code != exitRunFailed {
		t.Fatalf("exit code = %d, want %d", code, exitRunFailed)
	}
	wantStdout := "node: ok\n" +
		"acpx: ok\n" +
		doctorReadyAdapterLine +
		"profiles: ok (0 distinct tuples; 0 category references)\n" +
		doctorBuiltinRecommendationsLine() +
		"pre-pr-review: ok (provider=codex; source=default)\n" +
		doctorReadyReadinessLines +
		"skills: failed (Repository Skill Set readiness requires a Git repository; next: run roundfix doctor from a Git repository)\n" +
		"claude-auto-compact: skipped (the home directory is unknown)\n" +
		"baseline-rules: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
		"baseline-claude-link: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
		"baseline-export: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
		"baseline-docs: skipped (no Setup Manifest at docs/agents/setup-context.json)\n" +
		"flow-permissions: skipped (outside a Git repository)\n" +
		"residue: ok (no process residue found)\n" +
		"storage: ok (no Run Database)\n" +
		"codex: ok\n"
	if got := stdout.String(); got != wantStdout {
		t.Fatalf("unexpected stdout:\n got: %q\nwant: %q", got, wantStdout)
	}
	if skillCalls != 0 {
		t.Fatalf("repository checker calls = %d, want 0", skillCalls)
	}
	wantCalls := []string{
		HealthCheckNode,
		HealthCheckACPX,
		HealthCheckAdapter,
		HealthCheckAdapter,
		HealthCheckProfiles,
		HealthCheckCodex,
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("independent check order = %v, want %v", calls, wantCalls)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no stderr, got %q", stderr.String())
	}
}

func TestRunDoctorRealRepositoryCheckDoesNotMutateState(t *testing.T) {
	t.Parallel()
	homeDir := t.TempDir()
	repoDir := t.TempDir()
	setCommandEnvironmentForTest(t, homeDir, repoDir)
	gittest.MarkRepository(t, repoDir)
	writeDoctorReadyRepositoryFixture(t, repoDir)
	external, manifestOK, err := resolveExternalSkillRequirement(repoDir)
	if err != nil {
		t.Fatalf("resolve Doctor external skill requirement: %v", err)
	}
	if !manifestOK {
		t.Fatal("resolve Doctor external skill requirement reported unreadable Setup Manifest")
	}

	userConfigPath := filepath.Join(homeDir, ".roundfix", "config.yml")
	mustMkdir(t, filepath.Dir(userConfigPath))
	mustWrite(t, userConfigPath, roundconfig.DefaultConfigYAML())
	mustWrite(t, filepath.Join(homeDir, ".roundfix", "state-marker"), "user state\n")
	mustWrite(t, filepath.Join(repoDir, ".roundfixrc.yml"), roundconfig.DefaultConfigYAML())
	mustMkdir(t, filepath.Join(repoDir, ".roundfix"))
	mustWrite(t, filepath.Join(repoDir, ".roundfix", "run-marker"), "repository state\n")

	snapshotRoots := map[string]string{
		"repository":      repoDir,
		"roundfix home":   filepath.Join(homeDir, ".roundfix"),
		"repository data": filepath.Join(repoDir, ".roundfix"),
		"skill state":     filepath.Join(repoDir, ".agents", "skills"),
	}
	beforeRoots := make(map[string]map[string]doctorPathSnapshot, len(snapshotRoots))
	for name, root := range snapshotRoots {
		beforeRoots[name] = snapshotDoctorPath(t, root)
	}
	beforeUserConfig := mustReadBytes(t, userConfigPath)
	lockPath := filepath.Join(repoDir, "skills-lock.json")
	beforeLock := mustReadBytes(t, lockPath)

	checker := newDoctorFakeHealthChecker(
		CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
	)
	withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
		Config:            roundconfig.Builtin(),
		GitRoot:           repoDir,
		HomeDir:           homeDir,
		UserConfigPath:    userConfigPath,
		ProjectConfigPath: filepath.Join(repoDir, ".roundfixrc.yml"),
	}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
		return profileProofResult{}
	})
	updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
		dependencies.doctor.resolveExternal = resolveExternalSkillRequirement
		dependencies.doctor.checkSkills = skills.CheckRepositoryWithExternal
		dependencies.doctor.verificationCapacity = defaultDoctorDependencies().verificationCapacity
	})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

	if code != exitOK {
		t.Fatalf("exit code = %d, want %d; stdout=%q stderr=%q", code, exitOK, stdout.String(), stderr.String())
	}
	wantStdout := "node: ok\n" +
		"acpx: ok\n" +
		doctorReadyAdapterLine +
		"profiles: ok (0 distinct tuples; 0 category references)\n" +
		doctorBuiltinRecommendationsLine() +
		"pre-pr-review: ok (provider=codex; source=default)\n" +
		doctorReadyReadinessLines +
		fmt.Sprintf(
			"skills: ok (%d required: %d Roundfix-owned, %d external)\n",
			len(skills.Names())+len(external),
			len(skills.Names()),
			len(external),
		) +
		authoringRecommendationDoctorLine + "\n" + authoringRecommendationBlock +
		"claude-auto-compact: warn (opus not set; next: run /autocompact 300k in Claude on each model named)\n" +
		"baseline-rules: warn (DR-BASELINE-RULES-UNREAD: read misplaced-rule Setup Manifest: baseline.preservation.managed-refresh.manifest.invalid; next: re-run roundfix doctor after fixing the Setup Manifest)\n" +
		"baseline-claude-link: warn (DR-BASELINE-CLAUDE-LINK: AGENTS.md is not a regular file; next: make AGENTS.md the root instruction file, then run roundfix baseline update)\n" +
		"baseline-export: skipped (the Secondbrain is turned off in the Setup Manifest)\n" +
		"baseline-docs: warn (2 departure(s) from the documentation rules; next: see each line; roundfix baseline update fills an Amendment List and removes a retired ADR)\n" +
		"  DR-DOCS-REQUIRED-MISSING: README.md is missing\n" +
		"  DR-DOCS-REQUIRED-MISSING: the glossary is missing\n" +
		"flow-permissions: skipped (no harness files in this repository)\n" +
		"residue: ok (no process residue found)\n" +
		"storage: ok (no Run Database)\n" +
		"verification-capacity: ok (runs.max_verifying 1; 0 held, 0 waiting)\n" +
		"codex: ok\n"
	if got := stdout.String(); got != wantStdout {
		t.Fatalf("unexpected stdout:\n got: %q\nwant: %q", got, wantStdout)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no stderr, got %q", stderr.String())
	}
	for name, root := range snapshotRoots {
		if after := snapshotDoctorPath(t, root); !reflect.DeepEqual(after, beforeRoots[name]) {
			t.Fatalf("Doctor mutated %s:\nbefore=%#v\nafter=%#v", name, beforeRoots[name], after)
		}
	}
	if after := mustReadBytes(t, userConfigPath); !bytes.Equal(after, beforeUserConfig) {
		t.Fatalf("Doctor mutated User Config:\nbefore=%q\nafter=%q", beforeUserConfig, after)
	}
	if after := mustReadBytes(t, lockPath); !bytes.Equal(after, beforeLock) {
		t.Fatalf("Doctor mutated skills lock:\nbefore=%q\nafter=%q", beforeLock, after)
	}
}

func TestDoctorLeavesAnObsoleteLockEntryUntouched(t *testing.T) {
	t.Parallel()
	homeDir := t.TempDir()
	repoDir := t.TempDir()
	setCommandEnvironmentForTest(t, homeDir, repoDir)
	gittest.MarkRepository(t, repoDir)
	writeDoctorReadyRepositoryFixture(t, repoDir)

	lockPath := filepath.Join(repoDir, "skills-lock.json")
	var lock map[string]any
	if err := json.Unmarshal(mustReadBytes(t, lockPath), &lock); err != nil {
		t.Fatalf("decode Doctor skills lock fixture: %v", err)
	}
	lock["skills"].(map[string]any)["obsolete-task05"] = map[string]any{
		"computedHash": "no-longer-required",
	}
	lockBytes, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		t.Fatalf("encode Doctor skills lock fixture: %v", err)
	}
	if err := os.WriteFile(lockPath, append(lockBytes, '\n'), 0o644); err != nil {
		t.Fatalf("write Doctor skills lock fixture: %v", err)
	}
	before := mustReadBytes(t, lockPath)

	checker := newDoctorFakeHealthChecker(
		CheckResult{Name: HealthCheckNode, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK},
		CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK},
	)
	withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{
		Config:  roundconfig.Builtin(),
		GitRoot: repoDir,
		HomeDir: homeDir,
	}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
		return profileProofResult{}
	})
	updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
		dependencies.doctor.resolveExternal = resolveExternalSkillRequirement
		dependencies.doctor.checkSkills = skills.CheckRepositoryWithExternal
	})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := runCLI(t, []string{"doctor"}, &stdout, &stderr)

	if code != exitOK || stderr.Len() != 0 {
		t.Fatalf("Doctor exit = %d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "skills: ok") {
		t.Fatalf("Doctor did not report Repository Skill Set readiness: %q", stdout.String())
	}
	if after := mustReadBytes(t, lockPath); !bytes.Equal(after, before) {
		t.Fatalf("Doctor changed obsolete lock entry:\nbefore=%s\nafter=%s", before, after)
	}
}

func TestRunDoctorRejectsArguments(t *testing.T) {
	t.Parallel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := runCLI(t, []string{"doctor", "extra"}, &stdout, &stderr)

	if code != exitPreflight {
		t.Fatalf("expected exit code %d, got %d", exitPreflight, code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected no stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "unexpected argument \"extra\"") {
		t.Fatalf("expected argument diagnostic, got %q", stderr.String())
	}
}

func newDoctorFakeHealthChecker(node, acpx, codex CheckResult) *doctorFakeHealthChecker {
	return &doctorFakeHealthChecker{
		node:  node,
		acpx:  acpx,
		codex: codex,
	}
}

type doctorFakeHealthChecker struct {
	node            CheckResult
	acpx            CheckResult
	adapter         CheckResult
	adapterResults  map[string]CheckResult
	agentResult     CheckResult
	codex           CheckResult
	agentRequests   []agent.ProbeRequest
	adapterRuntimes []agent.RuntimeSpec
	nodeCalls       int
	acpxCalls       int
	adapterCalls    int
	codexCalls      int
	recordCall      func(string)
}

func (checker *doctorFakeHealthChecker) Node(context.Context) CheckResult {
	checker.nodeCalls++
	checker.record(HealthCheckNode)
	return checker.node
}

func (checker *doctorFakeHealthChecker) ACPX(context.Context) CheckResult {
	checker.acpxCalls++
	checker.record(HealthCheckACPX)
	return checker.acpx
}

func (checker *doctorFakeHealthChecker) Adapter(_ context.Context, runtime agent.RuntimeSpec) CheckResult {
	checker.adapterCalls++
	checker.adapterRuntimes = append(checker.adapterRuntimes, runtime)
	checker.record(HealthCheckAdapter)
	if result, ok := checker.adapterResults[runtime.ID]; ok {
		return result
	}
	if checker.adapter.Name != "" {
		return checker.adapter
	}
	if runtime.ID == "claude" {
		return CheckResult{Name: HealthCheckAdapter, Status: CheckStatusOK, Detail: "claude-agent-acp"}
	}
	if runtime.ID == "codex" {
		return CheckResult{Name: HealthCheckAdapter, Status: CheckStatusOK, Detail: "codex-acp"}
	}
	return checker.adapter
}

func (checker *doctorFakeHealthChecker) Agent(_ context.Context, req agent.ProbeRequest) CheckResult {
	checker.agentRequests = append(checker.agentRequests, req)
	return checker.agentResult
}

func (checker *doctorFakeHealthChecker) Codex(context.Context) CheckResult {
	checker.codexCalls++
	checker.record(HealthCheckCodex)
	return checker.codex
}

func (checker *doctorFakeHealthChecker) record(name string) {
	if checker.recordCall != nil {
		checker.recordCall(name)
	}
}

type doctorRepositoryLockFixture struct {
	Version int                                         `json:"version"`
	Skills  map[string]doctorRepositoryLockSkillFixture `json:"skills"`
}

type doctorRepositoryLockSkillFixture struct {
	ComputedHash string `json:"computedHash"`
}

func writeDoctorSetupManifest(t *testing.T, root string, modules []string) {
	t.Helper()
	data, err := json.Marshal(struct {
		Modules []string `json:"modules"`
	}{Modules: modules})
	if err != nil {
		t.Fatalf("encode Doctor Setup Manifest fixture: %v", err)
	}
	manifestPath := filepath.Join(root, "docs", "agents", "setup-context.json")
	mustMkdir(t, filepath.Dir(manifestPath))
	mustWrite(t, manifestPath, string(append(data, '\n')))
}

func writeDoctorReadyRepositoryFixture(t *testing.T, root string) {
	t.Helper()
	writeDoctorSetupManifest(t, root, []string{"core", "go", "cli-surface", "tui-surface"})
	external, ok, err := resolveExternalSkillRequirement(root)
	if err != nil {
		t.Fatalf("resolve Doctor external skill fixture: %v", err)
	}
	if !ok {
		t.Fatal("resolve Doctor external skill fixture reported unreadable Setup Manifest")
	}
	skillsRoot := filepath.Join(root, ".agents", "skills")
	files, err := skills.Files()
	if err != nil {
		t.Fatalf("read embedded Repository Skill Set: %v", err)
	}
	for _, file := range files {
		path := filepath.Join(skillsRoot, filepath.FromSlash(file.Path))
		mustMkdir(t, filepath.Dir(path))
		if err := os.WriteFile(path, file.Data, 0o644); err != nil {
			t.Fatalf("write embedded skill artifact %q: %v", path, err)
		}
	}

	lock := doctorRepositoryLockFixture{
		Version: 1,
		Skills:  make(map[string]doctorRepositoryLockSkillFixture, len(external)),
	}
	for _, name := range external {
		skillRoot := filepath.Join(skillsRoot, name)
		mustMkdir(t, skillRoot)
		mustWrite(t, filepath.Join(skillRoot, "SKILL.md"), name+"\n")
		hash, err := skills.SkillFolderHash(t.Context(), skillRoot)
		if err != nil {
			t.Fatalf("hash external skill fixture %q: %v", name, err)
		}
		lock.Skills[name] = doctorRepositoryLockSkillFixture{ComputedHash: hash}
	}
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		t.Fatalf("encode Doctor skills lock fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "skills-lock.json"), append(data, '\n'), 0o644); err != nil {
		t.Fatalf("write Doctor skills lock fixture: %v", err)
	}
}

type doctorPathSnapshot struct {
	Mode os.FileMode
	Data string
}

func snapshotDoctorPath(t *testing.T, root string) map[string]doctorPathSnapshot {
	t.Helper()
	snapshot := make(map[string]doctorPathSnapshot)
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		item := doctorPathSnapshot{Mode: info.Mode()}
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			item.Data = string(data)
		}
		snapshot[filepath.ToSlash(relative)] = item
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot Doctor path %q: %v", root, err)
	}
	return snapshot
}

func mustReadBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func withDoctorFakeDeps(t *testing.T, checker HealthChecker) {
	t.Helper()
	withDoctorFakeLoaded(t, checker, roundconfig.Loaded{
		Config:  roundconfig.Builtin(),
		GitRoot: "/repo/project",
		HomeDir: "/home/roundfix-test",
	})
}

func withDoctorFakeLoaded(t *testing.T, checker HealthChecker, loaded roundconfig.Loaded) {
	withDoctorFakeLoadedAndReadiness(t, checker, loaded, defaultDoctorDependencies().profileReadiness)
}

func withDoctorFakeLoadedAndReadiness(t *testing.T, checker HealthChecker, loaded roundconfig.Loaded, readiness func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult) {
	t.Helper()
	dependencies := doctorDependencies{
		readiness: doctorReadyReadiness,
		loadConfig: func(roundconfig.LoadOptions) (roundconfig.Loaded, error) {
			return loaded, nil
		},
		healthChecker: func(roundconfig.Loaded, string) HealthChecker {
			return checker
		},
		profileReadiness: readiness,
		resolveExternal: func(string) ([]string, bool, error) {
			return skills.Recommended(), true, nil
		},
		checkSkills: func(context.Context, string, []string) (skills.RepositoryReadiness, error) {
			return skills.RepositoryReadiness{
				OwnedRequired:    14,
				ExternalRequired: 25,
			}, nil
		},
		residue: func(context.Context, string) []CheckResult {
			return []CheckResult{{
				Name:   HealthCheckResidue,
				Status: CheckStatusOK,
				Detail: "no process residue found",
			}}
		},
		storage: func(context.Context, roundconfig.Loaded) []CheckResult {
			return []CheckResult{{
				Name:   HealthCheckStorage,
				Status: CheckStatusOK,
				Detail: "no Run Database",
			}}
		},
	}
	updateCommandDependenciesForTest(t, func(commandDependencies *commandDependencies) {
		commandDependencies.doctor = dependencies
	})
}

func withDoctorLiveDeps(t *testing.T, checker HealthChecker) {
	t.Helper()
	dependencies := defaultDoctorDependencies()
	dependencies.readiness = doctorReadyReadiness
	dependencies.healthChecker = func(roundconfig.Loaded, string) HealthChecker { return checker }
	dependencies.resolveExternal = func(string) ([]string, bool, error) {
		return skills.Recommended(), true, nil
	}
	dependencies.checkSkills = func(context.Context, string, []string) (skills.RepositoryReadiness, error) {
		return skills.RepositoryReadiness{
			OwnedRequired:    14,
			ExternalRequired: 25,
		}, nil
	}
	dependencies.residue = func(context.Context, string) []CheckResult {
		return []CheckResult{{
			Name:   HealthCheckResidue,
			Status: CheckStatusOK,
			Detail: "no process residue found",
		}}
	}
	dependencies.storage = func(context.Context, roundconfig.Loaded) []CheckResult {
		return []CheckResult{{
			Name:   HealthCheckStorage,
			Status: CheckStatusOK,
			Detail: "no Run Database",
		}}
	}
	updateCommandDependenciesForTest(t, func(commandDependencies *commandDependencies) {
		commandDependencies.doctor = dependencies
	})
}

func assertDoctorPathMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected %s to be absent, got error %v", path, err)
	}
}

// Include the two subsequent Task's line names in ready fixtures, so existing
// Doctor tests remain offline as the Spec's readiness component grows.
const doctorReadyReadinessLines = "gh: ok\ngit: ok\nremote: ok\ntoolchain: ok\nenvironment: ok\n"

func doctorReadyReadiness(context.Context, roundconfig.Loaded) []CheckResult {
	var results []CheckResult
	for _, name := range []string{HealthCheckGH, HealthCheckGit, HealthCheckRemote, HealthCheckToolchain, HealthCheckEnvironment} {
		results = append(results, CheckResult{Name: name, Status: CheckStatusOK})
	}
	return results
}
