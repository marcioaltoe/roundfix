package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	roundconfig "roundfix/internal/config"
	"roundfix/skills"
)

func TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules(t *testing.T) {
	t.Parallel()
	for _, shape := range []string{"absent", "installed and locked"} {
		t.Run(shape, func(t *testing.T) {
			repo := newBaselineUpdateRepository(t)
			installPreviewOwnedSkills(t, repo)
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
			if shape == "installed and locked" {
				commitBaselinePlanTestRepository(t, repo)
			}
			beforeLock := mustReadBytes(t, lockPath)
			beforeTree := baselinePlanTestTree(t, repo)
			for _, approve := range []bool{false, true} {
				args := []string{"baseline", "update", "--repo", repo, "--no-history", "--format=json"}
				if approve {
					args = append(args, "--yes")
				}
				result, out, stderr, code := runBaselineUpdateTestCommand(t, t.Context(), args...)
				if code != exitOK || stderr != "" || result.Skills.Status == "missing" || len(result.Skills.Retired) != 0 || len(result.Skills.Deleted) != 0 || strings.Contains(out, `"missing"`) {
					t.Fatalf("approval=%t exit=%d stdout=%s stderr=%s", approve, code, out, stderr)
				}
			}
			if !bytes.Equal(beforeLock, mustReadBytes(t, lockPath)) || beforeTree != baselinePlanTestTree(t, repo) {
				t.Fatal("update changed optional skill or lock")
			}
			checker := newDoctorFakeHealthChecker(CheckResult{Name: HealthCheckNode, Status: CheckStatusOK}, CheckResult{Name: HealthCheckACPX, Status: CheckStatusOK}, CheckResult{Name: HealthCheckCodex, Status: CheckStatusOK})
			withDoctorFakeLoadedAndReadiness(t, checker, roundconfig.Loaded{Config: roundconfig.Builtin(), GitRoot: repo}, func(context.Context, roundconfig.Config, []roundconfig.WorkCategory, string) profileProofResult {
				return profileProofResult{}
			})
			updateCommandDependenciesForTest(t, func(dependencies *commandDependencies) {
				dependencies.doctor.resolveExternal = resolveExternalSkillRequirement
				dependencies.doctor.checkSkills = skills.CheckRepositoryWithExternal
			})
			var stdout, stderr bytes.Buffer
			code := runCLI(t, []string{"doctor"}, &stdout, &stderr)
			if code != exitOK || !strings.Contains(stdout.String(), "skills: ok") {
				t.Fatalf("Doctor exit=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
			}
		})
	}
}
