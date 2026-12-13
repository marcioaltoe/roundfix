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
			readOwnedLock := func(t *testing.T) map[string]any {
				t.Helper()
				var fresh map[string]any
				if err := json.Unmarshal(mustReadBytes(t, lockPath), &fresh); err != nil {
					t.Fatalf("decode lock after owned hashes: %v", err)
				}
				entries, ok := fresh["skills"].(map[string]any)
				if !ok || entries == nil {
					t.Fatal("missing or malformed skills map after owned hashes")
				}
				if _, exists := entries["golang-lint"]; exists {
					t.Fatal("optional lock entry exists after owned hashes")
				}
				return fresh
			}
			if !t.Run("after_owned_hashes", func(t *testing.T) { readOwnedLock(t) }) {
				t.Fatal("invalid lock after owned hashes; refusing optional insertion")
			}
			// Validate in the parent too: selecting approved_update skips its sibling checks.
			lock = readOwnedLock(t)
			const relative = ".agents/skills/golang-lint/SKILL.md"
			const optionalContents = "# Optional lint guidance\n"
			optionalDirectory := filepath.Join(repo, ".agents/skills/golang-lint")
			var expectedEntry map[string]any
			if shape == "installed and locked" {
				writeBaselinePlanTestFile(t, repo, relative, optionalContents)
				hash, err := skills.SkillFolderHash(t.Context(), optionalDirectory)
				if err != nil {
					t.Fatal(err)
				}
				expectedEntry = map[string]any{"computedHash": hash}
				lock["skills"].(map[string]any)["golang-lint"] = expectedEntry
				data, err := json.Marshal(lock)
				if err != nil {
					t.Fatal(err)
				}
				mustWrite(t, lockPath, string(data))
			}
			beforeLock := mustReadBytes(t, lockPath)
			checkFixture := func(t *testing.T) {
				t.Helper()
				var fresh map[string]any
				if err := json.Unmarshal(beforeLock, &fresh); err != nil {
					t.Fatalf("decode final fixture lock: %v", err)
				}
				entries, ok := fresh["skills"].(map[string]any)
				if !ok || entries == nil {
					t.Fatal("missing or malformed final skills map")
				}
				entry, exists := entries["golang-lint"]
				if shape == "absent" {
					if exists {
						t.Fatal("optional lock entry exists")
					}
					for _, path := range []string{optionalDirectory, filepath.Join(repo, relative)} {
						if _, err := os.Lstat(path); !os.IsNotExist(err) {
							t.Fatalf("optional path %s is not absent: %v", path, err)
						}
					}
					return
				}
				if !exists || !reflect.DeepEqual(entry, expectedEntry) {
					t.Fatalf("optional lock entry = %#v, want %#v", entry, expectedEntry)
				}
				if contents := mustReadBytes(t, filepath.Join(repo, relative)); !bytes.Equal(contents, []byte(optionalContents)) {
					t.Fatalf("optional file bytes = %q, want %q", contents, optionalContents)
				}
			}
			fixtureCheck := "absent_on_disk"
			if shape == "installed and locked" {
				fixtureCheck = "installed_on_disk"
			}
			fixtureCheckRan := false
			if !t.Run(fixtureCheck, func(t *testing.T) {
				fixtureCheckRan = true
				checkFixture(t)
			}) {
				return
			}
			// Selecting approved_update skips the named disk check.
			if !fixtureCheckRan {
				checkFixture(t)
			}
			commitBaselinePlanTestRepository(t, repo)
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
