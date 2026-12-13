package skills

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"roundfix/internal/authoringguard"
	"roundfix/internal/mdtree"
	"roundfix/internal/skillhash"
)

//go:embed roundfix write-idea write-prd write-techspec write-tasks setup-context-driven implement-task brainstorming business-analyst archive-spec qa-gate evidence-gate recommended.txt
var embedded embed.FS

// skillNames is the Roundfix-owned skill bundle shipped in the binary: the
// operational roundfix skill plus the 11 authorial workflow skills. Kept in
// sync with the Makefile OWNED_SKILLS list by make skills-sync/skills-sync-check.
var skillNames = []string{
	"roundfix",
	"write-idea", "write-prd", "write-techspec", "write-tasks",
	"setup-context-driven", "implement-task",
	"brainstorming", "business-analyst",
	"archive-spec", "qa-gate", "evidence-gate",
}

const ownedSkillMinimumVersion = "0.0.2"

// ownedSkillMinimumVersions follows the versions declared by the embedded
// bundle. An embedded skill without a valid version keeps the base minimum.
var ownedSkillMinimumVersions = embeddedOwnedSkillVersions()

func embeddedOwnedSkillVersions() map[string]string {
	versions := make(map[string]string, len(skillNames))
	for _, name := range skillNames {
		versions[name] = ownedSkillMinimumVersion
		data, err := embedded.ReadFile(name + "/SKILL.md")
		if err != nil {
			continue
		}
		metadata, ok := parseSkillFrontmatter(string(data))
		version := strings.TrimSpace(metadata.Version)
		if ok && ValidVersion(version) {
			versions[name] = version
		}
	}
	return versions
}

type File struct {
	Skill string
	Path  string
	Data  []byte
}

type Diagnostic struct {
	Path    string
	Message string
}

type openAIManifest struct {
	Name         string `yaml:"name"`
	EntryPoint   string `yaml:"entrypoint"`
	RuntimeHints struct {
		Command string `yaml:"command"`
	} `yaml:"runtime_hints"`
	Runtime struct {
		Hints struct {
			Command string `yaml:"command"`
		} `yaml:"hints"`
	} `yaml:"runtime"`
}

type InstallRequest struct {
	Authoring                 *AuthoringDeclaration
	DeferClaudeAuthoringGuard bool
	Target                    string
	TargetDirs                map[string]string
	ProjectDir                string
}

type InstalledTarget struct {
	Target string
	Dir    string
	Files  int
}

type InstallResult struct {
	Authoring AuthoringInstall
	Targets   []InstalledTarget
}

func Names() []string {
	return append([]string{}, skillNames...)
}

func Files() ([]File, error) {
	files := make([]File, 0)
	for _, skill := range skillNames {
		err := fs.WalkDir(embedded, skill, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			data, err := embedded.ReadFile(path)
			if err != nil {
				return err
			}
			files = append(files, File{
				Skill: skill,
				Path:  path,
				Data:  data,
			})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("read embedded skill %s: %w", skill, err)
		}
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].Path < files[j].Path
	})
	return files, nil
}

// SkillFolderHash returns the external skills CLI digest for a local skill
// directory without following links or reading excluded dependency metadata.
func SkillFolderHash(ctx context.Context, root string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("hash skill folder %q: %w", root, err)
	}
	info, err := os.Lstat(root)
	if err != nil {
		return "", fmt.Errorf("inspect skill folder %q: %w", root, err)
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return "", fmt.Errorf("inspect skill folder %q: root is a symbolic link", root)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("inspect skill folder %q: root is not a directory", root)
	}

	return skillFolderHash(ctx, os.DirFS(root), ".", root)
}

func skillFolderHash(ctx context.Context, tree fs.FS, root string, displayRoot string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("hash skill folder %q: %w", displayRoot, err)
	}
	var files []skillhash.File
	if err := fs.WalkDir(tree, root, func(path string, entry fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("walk skill folder %q: %w", displayRoot, err)
		}
		relative := path
		if path == root {
			relative = "."
		} else if root != "." {
			relative = strings.TrimPrefix(path, root+"/")
		}
		fullPath := filepath.Join(displayRoot, filepath.FromSlash(relative))
		if walkErr != nil {
			return fmt.Errorf("walk skill folder entry %q: %w", fullPath, walkErr)
		}
		if path == root {
			return nil
		}
		entryInfo, err := entry.Info()
		if err != nil {
			return fmt.Errorf("inspect skill folder entry %q: %w", fullPath, err)
		}
		mode := entryInfo.Mode()
		if mode&fs.ModeSymlink != 0 {
			return fmt.Errorf("inspect skill folder entry %q: symbolic links are not supported", fullPath)
		}
		if mode.IsDir() {
			if entry.Name() == ".git" || entry.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		if !mode.IsRegular() {
			return fmt.Errorf("inspect skill folder entry %q: special files are not supported", fullPath)
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("read skill folder file %q: %w", fullPath, err)
		}
		data, err := fs.ReadFile(tree, path)
		if err != nil {
			return fmt.Errorf("read skill folder file %q: %w", fullPath, err)
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("read skill folder file %q: %w", fullPath, err)
		}
		files = append(files, skillhash.File{
			Path:    filepath.ToSlash(relative),
			Content: data,
		})
		return nil
	}); err != nil {
		return "", fmt.Errorf("hash skill folder %q: %w", displayRoot, err)
	}
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("hash skill folder %q: %w", displayRoot, err)
	}

	return skillhash.Sum(files), nil
}

func Check() []Diagnostic {
	return CheckReadiness().Diagnostics
}

// CheckReadiness validates the embedded owned bundle and preserves
// unversioned as a non-blocking state distinct from both pass and failure.
func CheckReadiness() BundleReadiness {
	banned := []string{
		"reference project",
		"Reference Project",
	}
	var diagnostics []Diagnostic
	var readiness []OwnedSkillReadiness
	files, err := Files()
	if err != nil {
		diagnostics = append(diagnostics, Diagnostic{
			Path:    "skills",
			Message: fmt.Sprintf("read owned skill bundle: %v", err),
		})
	} else {
		owned := checkOwnedSkillReadiness(skillNames, files)
		readiness = owned.Owned
		diagnostics = append(diagnostics, owned.Diagnostics...)
		diagnostics = append(diagnostics, checkThinSetupSkill(files)...)
	}

	diagnostics = append(diagnostics, checkRoundfixWording(embedded)...)

	// Authorial workflow skills also keep their generic language and branding
	// checks after the owned-set and minimum-version contract above.
	for _, skill := range skillNames {
		if skill == "roundfix" {
			continue
		}
		path := skill + "/SKILL.md"
		data, err := embedded.ReadFile(path)
		if err != nil {
			diagnostics = append(diagnostics, Diagnostic{Path: path, Message: "missing SKILL.md"})
			continue
		}
		text := string(data)
		switch name := frontmatterName(text); {
		case name == "":
			diagnostics = append(diagnostics, Diagnostic{Path: path, Message: "SKILL.md frontmatter is missing a name"})
		case name != skill:
			diagnostics = append(diagnostics, Diagnostic{Path: path, Message: fmt.Sprintf("frontmatter name %q does not match skill directory %q", name, skill)})
		}
		for _, phrase := range banned {
			if strings.Contains(text, phrase) {
				diagnostics = append(diagnostics, Diagnostic{Path: path, Message: fmt.Sprintf("contains banned reference branding %q", phrase)})
			}
		}
	}

	sort.Slice(diagnostics, func(i, j int) bool {
		if diagnostics[i].Path == diagnostics[j].Path {
			return diagnostics[i].Message < diagnostics[j].Message
		}
		return diagnostics[i].Path < diagnostics[j].Path
	})
	return BundleReadiness{Owned: readiness, Diagnostics: diagnostics}
}

func checkThinSetupSkill(files []File) []Diagnostic {
	var diagnostics []Diagnostic
	for _, file := range files {
		if file.Skill == "setup-context-driven" && file.Path != "setup-context-driven/SKILL.md" {
			diagnostics = append(diagnostics, Diagnostic{
				Path:    file.Path,
				Message: "setup-context-driven is a thin guidance skill and must not ship runtime, test, reference, or asset files",
			})
		}
	}
	return diagnostics
}

func checkOwnedSkillBundle(names []string, files []File) []Diagnostic {
	return checkOwnedSkillReadiness(names, files).Diagnostics
}

func checkOwnedSkillReadiness(names []string, files []File) BundleReadiness {
	var diagnostics []Diagnostic
	var readiness []OwnedSkillReadiness
	declared := make(map[string]int, len(names))
	for _, name := range names {
		declared[name]++
		if declared[name] > 1 {
			diagnostics = append(diagnostics, Diagnostic{
				Path:    name,
				Message: fmt.Sprintf("duplicate owned skill %q", name),
			})
		}
		if _, ok := ownedSkillMinimumVersions[name]; !ok {
			diagnostics = append(diagnostics, Diagnostic{
				Path:    name,
				Message: fmt.Sprintf("unexpected owned skill %q", name),
			})
		}
	}
	for name := range ownedSkillMinimumVersions {
		if declared[name] == 0 {
			diagnostics = append(diagnostics, Diagnostic{
				Path:    name,
				Message: fmt.Sprintf("missing owned skill %q", name),
			})
		}
	}

	filesByPath := make(map[string][]byte, len(files))
	for _, file := range files {
		if _, exists := filesByPath[file.Path]; exists {
			diagnostics = append(diagnostics, Diagnostic{
				Path:    file.Path,
				Message: "duplicate owned skill artifact",
			})
			continue
		}
		filesByPath[file.Path] = file.Data
	}
	for name, minimum := range ownedSkillMinimumVersions {
		path := name + "/SKILL.md"
		data, ok := filesByPath[path]
		if !ok {
			diagnostics = append(diagnostics, Diagnostic{
				Path:    path,
				Message: "missing owned SKILL.md",
			})
			continue
		}
		metadata, ok := parseSkillFrontmatter(string(data))
		if !ok {
			diagnostics = append(diagnostics, Diagnostic{
				Path:    path,
				Message: "SKILL.md frontmatter is invalid",
			})
			continue
		}
		if strings.TrimSpace(metadata.Name) != name {
			diagnostics = append(diagnostics, Diagnostic{
				Path:    path,
				Message: fmt.Sprintf("frontmatter name %q does not match skill directory %q", metadata.Name, name),
			})
		}
		declaredVersion := strings.TrimSpace(metadata.Version)
		state, err := Readiness(SkillVersion{Declared: declaredVersion, Source: path}, minimum)
		item := OwnedSkillReadiness{
			Skill:   name,
			Minimum: minimum,
			Found:   declaredVersion,
			Source:  path,
			State:   state,
		}
		if err != nil {
			item.Detail = err.Error()
		}
		readiness = append(readiness, item)
		if state == ReadinessBelow {
			diagnostics = append(diagnostics, Diagnostic{
				Path:    path,
				Message: item.Diagnostic(),
			})
		}
	}
	sort.Slice(readiness, func(i, j int) bool {
		return readiness[i].Skill < readiness[j].Skill
	})
	return BundleReadiness{Owned: readiness, Diagnostics: diagnostics}
}

type skillFrontmatter struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

func parseSkillFrontmatter(text string) (skillFrontmatter, bool) {
	var metadata skillFrontmatter
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "---") {
		return metadata, false
	}
	rest := strings.TrimPrefix(trimmed, "---")
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return metadata, false
	}
	if err := yaml.Unmarshal([]byte(rest[:end]), &metadata); err != nil {
		return skillFrontmatter{}, false
	}
	return metadata, true
}

// frontmatterName returns the name field from a SKILL.md YAML frontmatter block,
// or "" when there is none.
func frontmatterName(text string) string {
	metadata, ok := parseSkillFrontmatter(text)
	if !ok {
		return ""
	}
	return strings.TrimSpace(metadata.Name)
}

// Recommended returns the externally-managed skills (from skills-lock.json) that
// Roundfix recommends but does not ship. They install through the user's own
// skills tooling, never through roundfix.
func Recommended() []string {
	data, err := embedded.ReadFile("recommended.txt")
	if err != nil {
		return nil
	}
	var names []string
	for _, line := range strings.Split(string(data), "\n") {
		if s := strings.TrimSpace(line); s != "" {
			names = append(names, s)
		}
	}
	return names
}

func checkOpenAIManifest(path string, data []byte) []Diagnostic {
	var manifest openAIManifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return []Diagnostic{{Path: path, Message: fmt.Sprintf("parse skill manifest: %v", err)}}
	}
	var diagnostics []Diagnostic
	if strings.TrimSpace(manifest.Name) != "roundfix" {
		diagnostics = append(diagnostics, Diagnostic{Path: path, Message: "manifest field name must be roundfix"})
	}
	if strings.TrimSpace(manifest.EntryPoint) == "" {
		diagnostics = append(diagnostics, Diagnostic{Path: path, Message: "manifest field entrypoint is required"})
	}
	if strings.TrimSpace(openAIManifestCommand(manifest)) == "" {
		diagnostics = append(diagnostics, Diagnostic{Path: path, Message: "manifest runtime command is required"})
	}
	return diagnostics
}

func openAIManifestCommand(manifest openAIManifest) string {
	if command := strings.TrimSpace(manifest.RuntimeHints.Command); command != "" {
		return command
	}
	return strings.TrimSpace(manifest.Runtime.Hints.Command)
}

func Install(ctx context.Context, req InstallRequest) (InstallResult, error) {
	targets, err := targetDirs(req)
	if err != nil {
		return InstallResult{}, err
	}
	files, err := Files()
	if err != nil {
		return InstallResult{}, err
	}

	var authoring authoringInstallPlan
	var guard authoringguard.FilePlan
	project := (strings.TrimSpace(req.Target) == "" || strings.TrimSpace(req.Target) == "project") && strings.TrimSpace(req.TargetDirs["project"]) == ""
	if project {
		declared := false
		if req.Authoring != nil && req.Authoring.Harness == "claude" {
			for _, phase := range AuthoringPhases() {
				if _, ok := req.Authoring.Entries[phase.Key]; ok {
					declared = true
				}
			}
		}
		if !req.DeferClaudeAuthoringGuard {
			guard, err = authoringguard.PlanFile(req.ProjectDir, declared)
			if err != nil {
				return InstallResult{}, &WriteGuardError{Reason: err}
			}
		}
		authoring, err = prepareAuthoringInstall(ctx, req.ProjectDir, req.Authoring, files)
		if err != nil {
			return InstallResult{}, err
		}
	}
	if project {
		if err := ctx.Err(); err != nil {
			return InstallResult{}, err
		}
		if !req.DeferClaudeAuthoringGuard {
			if err := guard.PrepareDirectory(); err != nil {
				return InstallResult{}, &WriteGuardError{Reason: err}
			}
		}
	}
	result := InstallResult{Targets: make([]InstalledTarget, 0, len(targets))}
	result.Authoring = authoring.result
	if project && req.DeferClaudeAuthoringGuard {
		result.Authoring.WriteGuard = &WriteGuardReport{Path: ".claude/settings.json", Action: "deferred"}
	} else if guard.Action != "" {
		result.Authoring.WriteGuard = &WriteGuardReport{Path: ".claude/settings.json", Action: string(guard.Action)}
	}
	for _, target := range orderedTargets(targets) {
		if err := ctx.Err(); err != nil {
			return InstallResult{}, err
		}
		root := targets[target]
		count := 0
		for _, file := range files {
			dest := filepath.Join(root, file.Path)
			if err := writeInstalledFile(dest, file.Data); err != nil {
				return InstallResult{}, err
			}
			count++
		}
		result.Targets = append(result.Targets, InstalledTarget{
			Target: target,
			Dir:    root,
			Files:  count,
		})
	}
	if project {
		if err := ctx.Err(); err != nil {
			return InstallResult{}, err
		}
		if !req.DeferClaudeAuthoringGuard && guard.Action == "removed" {
			if err := guard.Apply(); err != nil {
				return InstallResult{}, &WriteGuardError{Reason: err}
			}
		}
		if err := authoring.apply(ctx, req.ProjectDir); err != nil {
			return InstallResult{}, err
		}
		if err := ctx.Err(); err != nil {
			return InstallResult{}, err
		}
		if !req.DeferClaudeAuthoringGuard && guard.Action != "removed" && guard.Action != "" {
			if err := guard.Apply(); err != nil {
				return InstallResult{}, &WriteGuardError{Reason: err}
			}
		}
	}
	return result, nil
}

func DefaultTargetDirs() (map[string]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory for skill install targets: %w", err)
	}
	return map[string]string{
		"codex":    filepath.Join(firstNonEmpty(os.Getenv("CODEX_HOME"), filepath.Join(home, ".codex")), "skills"),
		"claude":   filepath.Join(firstNonEmpty(os.Getenv("CLAUDE_HOME"), filepath.Join(home, ".claude")), "skills"),
		"opencode": filepath.Join(firstNonEmpty(os.Getenv("OPENCODE_HOME"), filepath.Join(home, ".opencode")), "skills"),
	}, nil
}

func targetDirs(req InstallRequest) (map[string]string, error) {
	target := strings.TrimSpace(req.Target)
	if target == "" {
		target = "project"
	}
	if target != "project" && target != "all" && target != "codex" && target != "claude" && target != "opencode" {
		return nil, fmt.Errorf("unsupported skill install target %q; supported values: project, codex, claude, opencode, all", target)
	}
	if target == "project" {
		return projectTargetDirs(req)
	}
	defaults, err := DefaultTargetDirs()
	if err != nil {
		return nil, err
	}
	for key, value := range req.TargetDirs {
		if strings.TrimSpace(value) == "" {
			continue
		}
		if _, ok := defaults[key]; !ok {
			return nil, fmt.Errorf("unsupported skill install target %q", key)
		}
		defaults[key] = value
	}
	if target == "all" {
		return defaults, nil
	}
	dir := defaults[target]
	if dir == "" {
		return nil, errors.New("skill install target directory is empty")
	}
	return map[string]string{target: dir}, nil
}

func projectTargetDirs(req InstallRequest) (map[string]string, error) {
	if dir := strings.TrimSpace(req.TargetDirs["project"]); dir != "" {
		return map[string]string{"project": dir}, nil
	}
	projectDir := strings.TrimSpace(req.ProjectDir)
	if projectDir == "" {
		return nil, errors.New("project skill install requires a project directory")
	}
	return map[string]string{"project": filepath.Join(projectDir, ".agents", "skills")}, nil
}

func orderedTargets(targets map[string]string) []string {
	order := []string{"project", "codex", "claude", "opencode"}
	ordered := make([]string, 0, len(targets))
	for _, target := range order {
		if _, ok := targets[target]; ok {
			ordered = append(ordered, target)
		}
	}
	return ordered
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func checkRoundfixWording(fsys fs.FS) []Diagnostic {
	banned := []string{"reference project", "Reference Project"}
	var diagnostics []Diagnostic
	// The operational roundfix skill carries a strict contract: required
	// wording, Roundfix branding, and a valid OpenAI manifest.
	roundfixRequired := map[string][]string{
		"roundfix/SKILL.md": {
			"Prefer `roundfix` commands over manual GitHub scraping.",
			"Report the Run ID",
			"state whenever you summarize progress.",
			"Review Runs (`fetch`, `resolve`, and `watch`) execute in the user's checkout",
			"Branch Integrity Preflight runs before any fetch, Agent Session",
			"`--skip-branch-integrity` is the only bypass",
			"watch ends CleanUnverified, exits `3`",
			"Roundfix publishes Outcome Comments",
			"adapter: ok",
			"profiles: ok",
			"@agentclientprotocol/codex-acp",
			"`--agent`, `--model`, and `--reasoning-effort` are all-or-none",
			"no liveness signal",
			"commit <path>",
			"Settle surface: <path>",
			"not advertised by runtime",
			"two spaces followed by `reason: <one line>`",
			"owner PID is provably dead",
			"`done` becomes `completed`",
			"This Verification Feedback retry never consumes a Round",
			"Do not manually resolve CodeRabbit threads",
			"Read every assigned Review Issue file completely",
			"Update only assigned Review Issue statuses",
			"Do not create commits inside an assigned Batch run.",
			"Do not push inside an assigned Batch run.",
			"Do not call GitHub, CodeRabbit, or other Review Source mutation APIs",
			"Do not edit unassigned Review Issue files.",
			"Do not mark any issue as `duplicated`",
			"rtk bun run --cwd <package-dir> <script> [args...]",
		},
		"roundfix/agents/openai.yaml": {
			"name: roundfix",
			"entrypoint: SKILL.md",
			"command: roundfix watch --source coderabbit --pr <number> --until-clean",
			"complete_override_command: roundfix implement --spec <slug> --agent <agent> --model <model> --reasoning-effort <effort>",
			"profile_readiness_command: roundfix profiles validate --json",
			"agent_selection_contract:",
			"review_run_contract:",
			"watch_outcome_contract:",
			"CleanUnverified with exit code",
			"review_source_contract:",
			"assigned Review Issue files during Batch runs",
			"Run state",
		},
	}
	for path, phrases := range roundfixRequired {
		var data []byte
		var text string
		var err error
		if path == "roundfix/SKILL.md" {
			text, err = mdtree.Text(fsys, path, "roundfix/references")
		} else {
			data, err = fs.ReadFile(fsys, path)
			text = string(data)
		}
		if err != nil {
			diagnostics = append(diagnostics, Diagnostic{Path: path, Message: "missing required skill artifact"})
			continue
		}
		if !strings.Contains(text, "Roundfix") && strings.HasSuffix(path, "SKILL.md") {
			diagnostics = append(diagnostics, Diagnostic{Path: path, Message: "skill must use Roundfix branding"})
		}
		for _, phrase := range phrases {
			if !strings.Contains(text, phrase) {
				diagnostics = append(diagnostics, Diagnostic{Path: path, Message: fmt.Sprintf("missing required wording %q", phrase)})
			}
		}
		for _, phrase := range banned {
			if strings.Contains(text, phrase) {
				diagnostics = append(diagnostics, Diagnostic{Path: path, Message: fmt.Sprintf("contains banned reference branding %q", phrase)})
			}
		}
		if path == "roundfix/agents/openai.yaml" {
			diagnostics = append(diagnostics, checkOpenAIManifest(path, data)...)
		}
	}

	return diagnostics
}
