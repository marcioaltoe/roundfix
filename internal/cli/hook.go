package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"roundfix/internal/authoringguard"
	"roundfix/internal/config"
	"roundfix/skills"
)

const hookUsage = `Usage:
  roundfix hook authoring-write

Runs a harness hook.

Exit codes:
  0  the hook let the call through or printed a refusal
  2  invalid argument
`

const authoringWriteUsage = `Usage:
  roundfix hook authoring-write

Reads one Claude Code PreToolUse JSON object from stdin. Prints a JSON denial
for an Authoring Artifact written by the session. Errors let the call through.
A non-empty ROUNDFIX_RUN_ID bypasses the guard before stdin is read.

Options:
  --help, -h  Show this help

Exit codes:
  0  the hook let the call through or printed a refusal
  2  invalid argument
`

func runHookCommand(ctx context.Context, args []string, stdout, stderr io.Writer, environment commandEnvironment) int {
	if len(args) == 0 || (len(args) == 1 && commandWantsHelp(args)) {
		fmt.Fprint(stdout, hookUsage)
		return 0
	}
	if args[0] != "authoring-write" {
		fmt.Fprintf(stderr, "roundfix: hook: unknown argument %q\n", args[0])
		return 2
	}
	if len(args) == 2 && commandWantsHelp(args[1:]) {
		fmt.Fprint(stdout, authoringWriteUsage)
		return 0
	}
	if len(args) != 1 {
		fmt.Fprintln(stderr, "roundfix: hook authoring-write: unexpected argument")
		return 2
	}
	deps := commandDependenciesForContext(ctx)
	if deps.getenv("ROUNDFIX_RUN_ID") != "" {
		return 0
	}
	var input struct {
		Event string `json:"hook_event_name"`
		Tool  string `json:"tool_name"`
		Cwd   string `json:"cwd"`
		Agent string `json:"agent_type"`
		Input struct {
			Path string `json:"file_path"`
		} `json:"tool_input"`
	}
	reader := deps.hookInput
	if reader == nil {
		reader = func() io.Reader { return os.Stdin }
	}
	decoder := json.NewDecoder(reader())
	var raw json.RawMessage
	if decoder.Decode(&raw) != nil || len(raw) == 0 || raw[0] != '{' || json.Unmarshal(raw, &input) != nil {
		return 0
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return 0
	}
	if input.Event != "PreToolUse" || (input.Tool != "Write" && input.Tool != "Edit") || input.Input.Path == "" {
		return 0
	}
	if _, ok := authoringguard.Kind(filepath.Base(input.Input.Path)); !ok {
		return 0
	}
	cwd := input.Cwd
	if cwd == "" {
		cwd = environment.workDir
	}
	if !filepath.IsAbs(cwd) {
		return 0
	}
	target := input.Input.Path
	if !filepath.IsAbs(target) {
		target = filepath.Join(cwd, target)
	}
	ancestor := filepath.Dir(target)
	for {
		info, err := os.Stat(ancestor)
		if err == nil && info.IsDir() {
			break
		}
		if err != nil && !os.IsNotExist(err) {
			return 0
		}
		parent := filepath.Dir(ancestor)
		if parent == ancestor {
			return 0
		}
		ancestor = parent
	}
	session := deps.getenv("CLAUDE_PROJECT_DIR")
	if session == "" {
		session = cwd
	}
	roots := []string{config.FindGitRoot(ancestor), config.FindGitRoot(session)}
	var candidates []authoringguard.Repository
	seen := map[string]bool{}
	for _, root := range roots {
		if root == "" || seen[root] {
			continue
		}
		seen[root] = true
		loaded, err := config.Load(config.LoadOptions{WorkDir: root, HomeDir: environment.homeDir, Stderr: io.Discard, WorktreeLocationOptional: true})
		if err != nil {
			return 0
		}
		specRoot, err := config.ResolveSpecsRootOrAbsent(loaded, root)
		if err != nil {
			return 0
		}
		repo := authoringguard.Repository{Root: root, SpecRoot: specRoot.Path}
		if h := loaded.Config.Skills.Authoring.Claude; h != nil {
			entries := []*config.AuthoringEntry{h.Idea, h.PRD, h.TechSpec, h.Tasks}
			for i, p := range skills.AuthoringPhases() {
				if entries[i] != nil {
					repo.Authors = append(repo.Authors, authoringguard.Author{Phase: p.Key, Subagent: p.Subagent})
				}
			}
		}
		candidates = append(candidates, repo)
	}
	decision := authoringguard.Decide(authoringguard.Call{Event: input.Event, Tool: input.Tool, Path: target, Cwd: cwd, AgentType: input.Agent}, candidates)
	if decision.Deny {
		output := struct {
			Output struct {
				Event    string `json:"hookEventName"`
				Decision string `json:"permissionDecision"`
				Reason   string `json:"permissionDecisionReason"`
			} `json:"hookSpecificOutput"`
		}{}
		output.Output.Event = "PreToolUse"
		output.Output.Decision = "deny"
		output.Output.Reason = decision.Reason
		_ = json.NewEncoder(stdout).Encode(output)
	}
	return 0
}
