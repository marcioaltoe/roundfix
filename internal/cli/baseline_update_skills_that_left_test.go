package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"roundfix/internal/baseline"
	roundconfig "roundfix/internal/config"
	"roundfix/skills"
)

func TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules(t *testing.T) {
	t.Parallel()
	for _, shape := range []string{"absent", "installed and locked"} {
		t.Run(shape, func(t *testing.T) {
			repo := newBaselineUpdateRepository(t)
			setCommandEnvironmentForTest(t, t.TempDir(), repo)
			setCommandEnvForTest(t, "XDG_CONFIG_HOME", t.TempDir())
			environment := commandEnvironmentForTest(t)
			source := t.TempDir() // Explicit offline source: an unexpected restore must fail locally.
			declaration, err := loadAuthoringDeclaration(environment, repo, &bytes.Buffer{})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := skills.Install(t.Context(), skills.InstallRequest{Target: "project", ProjectDir: repo, Authoring: declaration}); err != nil {
				t.Fatal(err)
			}
			installRequiredExternalSkills(t, repo)
			lockPath := filepath.Join(repo, "skills-lock.json")
			const relative = ".agents/skills/golang-lint/SKILL.md"
			if shape == "installed and locked" {
				writeBaselinePlanTestFile(t, repo, relative, "# Optional lint guidance\n")
				hash, err := skills.SkillFolderHash(t.Context(), filepath.Join(repo, ".agents/skills/golang-lint"))
				if err != nil {
					t.Fatal(err)
				}
				var lock map[string]any
				if err := json.Unmarshal(mustReadBytes(t, lockPath), &lock); err != nil {
					t.Fatal(err)
				}
				lock["skills"].(map[string]any)["golang-lint"] = map[string]any{"computedHash": hash}
				data, err := json.Marshal(lock)
				if err != nil {
					t.Fatal(err)
				}
				mustWrite(t, lockPath, string(data))
			}
			// Seed every owned entry, then use the production writer to prepare hashes.
			var lock map[string]any
			if err := json.Unmarshal(mustReadBytes(t, lockPath), &lock); err != nil {
				t.Fatal(err)
			}
			for _, name := range skills.Names() {
				lock["skills"].(map[string]any)[name] = map[string]any{}
			}
			data, err := json.Marshal(lock)
			if err != nil {
				t.Fatal(err)
			}
			mustWrite(t, lockPath, string(data))
			if _, err := baseline.RecordInstalledOwnedSkills(t.Context(), repo, skills.Names()); err != nil {
				t.Fatal(err)
			}
			commitBaselinePlanTestRepository(t, repo)
			if shape == "absent" {
				if _, err := os.Lstat(filepath.Join(repo, ".agents/skills/golang-lint")); !os.IsNotExist(err) {
					t.Fatalf("optional copy exists: %v", err)
				}
				if _, exists := lock["skills"].(map[string]any)["golang-lint"]; exists {
					t.Fatal("optional lock entry exists")
				}
			}
			beforeLock := mustReadBytes(t, lockPath)
			beforeTree := baselinePlanTestTree(t, repo)
			calls := 0
			var actual baselineUpdateSkillsResult
			var gotRequest baselineUpdateSkillsRequest
			stage := func(ctx context.Context, request baselineUpdateSkillsRequest) (baselineUpdateSkillsResult, error) {
				calls++
				gotRequest = request
				result, err := runBaselineUpdateSkillsStage(ctx, request)
				actual = result
				return result, err
			}
			run := func(t *testing.T, args ...string) (baselineUpdateResult, string, string, int) {
				t.Helper()
				var out, stderr bytes.Buffer
				code := runBaselineUpdateCommandWithSkillsStage(t.Context(), args, &out, &stderr, environment, stage)
				var result baselineUpdateResult
				if err := json.Unmarshal(out.Bytes(), &result); err != nil {
					t.Fatalf("decode: %v; stdout=%s stderr=%s", err, out.String(), stderr.String())
				}
				return result, out.String(), stderr.String(), code
			}
			args := []string{"--repo", repo, "--no-history", "--skills-source-dir", source, "--format=json"}
			preview, out, stderr, code := run(t, args...)
			if code != exitOK || stderr != "" || calls != 0 || preview.PlanDigest == "" || strings.Contains(out, `"missing"`) || len(preview.Skills.Retired) != 0 {
				t.Fatalf("preview exit=%d calls=%d stdout=%s stderr=%s", code, calls, out, stderr)
			}
			if !bytes.Equal(beforeLock, mustReadBytes(t, lockPath)) || beforeTree != baselinePlanTestTree(t, repo) {
				t.Fatal("preview changed fixture")
			}
			t.Run("approved_update", func(t *testing.T) {
				result, out, stderr, code := run(t, append(args, "--confirm-plan", preview.PlanDigest)...)
				if code != exitOK || !result.OK || stderr != "" || calls != 1 || gotRequest.Repository != repo || gotRequest.SourceDir != source || gotRequest.ProfileID == "" || result.ApprovedPlanDigest != preview.PlanDigest || actual.Status != baselineUpdateSkillsVerified || result.Skills.Status != actual.Status || !reflect.DeepEqual(result.Skills.Installed, actual.Installed) || actual.InstalledCount != len(skills.Names()) || len(actual.Restored) != 0 || len(actual.Drifted) != 0 || len(result.Skills.Retired) != 0 || len(result.Skills.Deleted) != 0 {
					t.Fatalf("approved exit=%d calls=%d actual=%+v stdout=%s stderr=%s", code, calls, actual, out, stderr)
				}
				if !bytes.Equal(beforeLock, mustReadBytes(t, lockPath)) || beforeTree != baselinePlanTestTree(t, repo) {
					t.Fatal("approved update changed skill tree or lock")
				}
			})
			checker := newDoctorFakeHealthChecker(CheckResult{Name: HealthCheckNode, Status: CheckStatusOK}, CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK}, CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK})
			withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{Config: roundconfig.Builtin(), GitRoot: repo}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
				return profileProofResult{}
			})
			updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
				dependencies.doctor.resolveExternal = resolveExternalSkillRequirement
				dependencies.doctor.checkSkills = skills.CheckRepositoryWithExternal
			})
			var stdout, doctorStderr bytes.Buffer
			code = runCLI(t, []string{"doctor"}, &stdout, &doctorStderr)
			if code != exitOK || !strings.Contains(stdout.String(), "skills: ok") {
				t.Fatalf("Doctor exit=%d stdout=%s stderr=%s", code, stdout.String(), doctorStderr.String())
			}
		})
	}
}
