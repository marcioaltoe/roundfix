package speccheck

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"roundfix/internal/spec"
)

const (
	// CodeRequirementPathsExclusive identifies a closed path list excluding a cited new path.
	CodeRequirementPathsExclusive = "SC-REQUIREMENT-PATHS-EXCLUSIVE"
	// CodeMeasurementBuildUnnamed identifies a resource ceiling without its measured build.
	CodeMeasurementBuildUnnamed = "SC-MEASUREMENT-BUILD-UNNAMED"
)

var (
	requirementMustPattern    = regexp.MustCompile(`(?i)\bMUST\b`)
	requirementClosingPattern = regexp.MustCompile(`(?i)(^|[^\pL\pN_])(only|só|somente|apenas)($|[^\pL\pN_])`)
	requirementPathPattern    = regexp.MustCompile(`^[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*/?$`)
	measurementWordPattern    = regexp.MustCompile(`(?i)(^|[^\pL\pN_])(memory|memória|RSS|heap|allocation|time|tempo|latency|duration|duração)($|[^\pL\pN_])`)
	measurementUnitPattern    = regexp.MustCompile(`(?i)(^|[^\pL\pN_.])[0-9]+(?:\.[0-9]+)?\s*(?:KB|MB|MiB|GB|GiB|ms|s)($|[^\pL\pN_])`)
	measurementBuildPattern   = regexp.MustCompile(`(?i)(^|[^\pL\pN_])(?:-race|race detector|binary|binário|build|make)($|[^\pL\pN_])`)
)

// ExclusivePathRequirements compares closed Requirement path lists with missing
// repository paths cited in the Task. It never executes authored commands.
func ExclusivePathRequirements(task spec.Task, content []byte, repoRoot string) []Finding {
	var cited []string
	section := ""
	for _, line := range strings.Split(string(content), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") || strings.HasPrefix(trimmed, "## ") {
			section = strings.TrimPrefix(trimmed, "## ")
			continue
		}
		if section == "Context" || section == "Requirements" || section == "References" {
			cited = append(cited, requirementPaths(line, task, repoRoot)...)
		}
	}
	var findings []Finding
	for _, requirement := range task.Requirements {
		if !requirementMustPattern.MatchString(requirement.Text) || !requirementClosingPattern.MatchString(requirement.Text) {
			continue
		}
		allowed := requirementPaths(requirement.Text, task, repoRoot)
		if len(allowed) < 2 {
			continue
		}
		for _, candidate := range cited {
			path, ok := resolveRepositoryPath(repoRoot, candidate)
			if !ok {
				continue
			}
			_, err := os.Stat(path)
			if !errors.Is(err, os.ErrNotExist) {
				continue
			}
			covered := false
			for _, listed := range allowed {
				if candidate == listed {
					covered = true
					break
				}
				if strings.HasPrefix(candidate, listed+"/") {
					info, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(listed)))
					// A missing listed parent can declare a directory to be created.
					if (err == nil && info.IsDir()) || errors.Is(err, os.ErrNotExist) {
						covered = true
						break
					}
				}
			}
			if covered {
				continue
			}
			findings = append(findings, Finding{
				Code: CodeRequirementPathsExclusive, Severity: SeverityError,
				Summary: fmt.Sprintf("%s closes its path list but cites missing path %s outside that list", task.File, candidate),
				Where:   []Location{{Path: task.File, Line: requirement.Line}},
				Fix:     "Include the new paths or their directories in this Requirement, or leave the path list open to the new files declared in Context.",
			})
			break
		}
	}
	return findings
}

func requirementPaths(text string, task spec.Task, repoRoot string) []string {
	var paths []string
	seen := make(map[string]bool)
	for _, match := range backtickPattern.FindAllStringSubmatch(text, -1) {
		path := match[1]
		if !requirementPathPattern.MatchString(path) || (!strings.Contains(path, "/") && !strings.Contains(path, ".")) {
			continue
		}
		if _, ok := resolveRepositoryPath(".", path); !ok {
			continue
		}
		path = filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
		// A resolving Task-relative citation is a Spec artifact, not a
		// repository-root path. Prefer the repository path when both exist.
		if !repositoryPathExists(repoRoot, path) {
			local := filepath.Join(filepath.Dir(task.File), filepath.FromSlash(path))
			if repositoryPathExists(repoRoot, local) {
				continue
			}
		}
		if !seen[path] {
			paths = append(paths, path)
			seen[path] = true
		}
	}
	return paths
}

// UnnamedMeasuredBuild reports resource ceilings whose Requirement does not
// name the build being measured. path is the Task's display path.
func UnnamedMeasuredBuild(task spec.Task, path string) []Finding {
	var findings []Finding
	for _, requirement := range task.Requirements {
		text := requirement.Text
		if !measurementWordPattern.MatchString(text) || !measurementUnitPattern.MatchString(text) || measurementBuildPattern.MatchString(text) {
			continue
		}
		findings = append(findings, Finding{
			Code: CodeMeasurementBuildUnnamed, Severity: SeverityGap,
			Summary: path + " declares a resource ceiling without naming its measured build",
			Where:   []Location{{Path: path, Line: requirement.Line}},
			Fix:     "Name the Measured Build beside the ceiling: the product binary, a build command such as make, or the test binary with -race / race detector, following the Task authoring rule.",
		})
	}
	return findings
}
