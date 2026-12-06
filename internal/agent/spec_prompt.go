package agent

import (
	"errors"
	"fmt"
	"strings"
)

// RunMessageRule keeps cross-project messaging with the Run's Supervisor.
const RunMessageRule = "Inside this Run, send no cross-project message: no decision request, finding or Spec event, through ai-memory or any other channel. Record a decision this work needs on its own line, Decision needed: <question>, in the Task's ## Result, or in the QA report in the QA gate, and hand back; the Supervisor session takes it from there."

// TaskPromptRequest carries the plain-string inputs for one Spec Task
// prompt. Inputs stay plain strings so the builders never depend on the
// Spec parser or any store/daemon package.
type TaskPromptRequest struct {
	SpecSlug    string
	TaskID      string
	TaskPath    string
	TaskContent string
	Context     SpecContextBundle
}

// SpecContextBundle is the path-only Task-start manifest that orients an
// Agent without embedding larger Spec, instruction, source, or diff content.
type SpecContextBundle struct {
	PRD               string
	TechSpec          string
	TaskGraph         string
	Instructions      []string
	Interfaces        []string
	PriorChangedFiles []string
	OmittedPriorFiles int
}

// taskExecutionInvariants states the ADR-0057 handoff contract the Agent must
// follow for one Spec Task. Every invariant lives in this one constant; the
// dedicated authorial-Skill Task aligns the protected implement-task skill.
const taskExecutionInvariants = `Execution invariants:
- ` + RunMessageRule + `
- Before editing, when the Spec Context Bundle lists docs/agents/skill-dispatch.md, read it, select only the triggers and activation bundles that match this Task's type, its declared paths and the work it asks for, and load each selected skill; never load a skill that matches nothing, and do not load a skill only a person can start.
- Name the skills you loaded in ## Result on one line, Skills loaded: <names>, or Skills loaded: none matched.
- Implement only this Task's slice; work that belongs to another Task is a follow-up note, not part of this diff.
- The Daemon owns Task status during Implement; do not edit the task file's status field.
- Do not run commands from the task file's ## Verification section; the Daemon runs them after your turn.
- Run focused implementation checks while working when useful.
- Append or update a ## Result section in the task file with implementation and focused-check evidence for each acceptance criterion.
- Hand back implementation-ready work without claiming the Task is completed or failed.
- Never commit, push, or open a pull request.
- Never edit the Task Graph manifest (_tasks.md) or any other task file.
- If the task file arrives with status: in_progress, a prior Run died mid-task; start the Task fresh. The work-target lock guarantees no live owner.
`

// qaGateContract states the QA contract the Agent must follow for one
// Spec, mirroring the qa-gate skill. Every rule lives in this one constant
// so the templating pass (work-plan item 5) replaces the contract in a
// single place.
const qaGateContract = `QA contract:
- ` + RunMessageRule + `
- Run every command in the foreground and wait for it to exit; never end the turn while a command you started is still running. The end of the turn is the end of the gate.
- Before building the matrix, when the Spec Context Bundle lists docs/agents/skill-dispatch.md, load the skills of its QA activation and of each trigger the Spec's declared surfaces match, and only those.
- Run the qa-gate process for this Spec. Each numbered qa Task Requirement that starts with MUST verify or MUST run is a declared verification Requirement, and the declared Requirements with the non-waivable sources are the coverage sources; otherwise the coverage sources are the PRD user stories and Goals, each non-QA Task's Acceptance Criteria and the declared intentional breaks.
- The non-waivable sources are the outside-evidence row, the Pull Request row, the repository Verification, each criterion a PRD Unreachable Acceptance declaration names and, when the PRD declares frontend, the frontend sweep.
- Every row names in its provenance the sources it covers; every source appears in at least one row, and no row covers anything else.
- Once the matrix exists, a finding blocks only the rows that depend on it; every other row still runs.
- A seeded row whose status is carried (established by: …; head: …) is not executed again: keep its identifier, status and provenance, and count it as passed. Execute every other row; the seeded Row carry-forward section names why each prior row re-runs.
- Declare inputs on every row you execute: repository_path for repository content, commit_range for a row that reads Task commits, their authorization or changed-file scope. Never write evidence_snapshots; the Daemon records it.
- Write the QA Report to the Spec's qa/ directory as qa-report-YYYY-MM-DD.md for the day's first report and qa-report-YYYY-MM-DD-NN.md with a numeric -NN suffix for same-day reruns.
- The QA Report frontmatter must carry the verdict: pass, fail, or partial, plus rows_blocked_environment, rows_blocked_finding, and rows_blocked_declared. Use verdict: pass when every runnable criterion passes, every environment-blocked row records its cause and equivalent observed or supervised evidence, and no row is declared-blocked, finding-blocked, or skipped. A nonzero rows_blocked_environment does not by itself prevent pass; a nonzero rows_blocked_finding or rows_blocked_declared does.
- Record environment variable names, never their values, and never persist the output of a command that prints the environment (env, printenv, set, export -p, declare -x, make -p); the Daemon refuses a QA Report whose files match a Secret Pattern.
- Never commit, push, or open a pull request.
`

// BuildTaskPrompt builds the prompt for one Spec Task: the Task identity,
// the execution invariants mirroring implement-task, and the full task
// file content embedded verbatim.
func BuildTaskPrompt(req TaskPromptRequest) (string, error) {
	if strings.TrimSpace(req.SpecSlug) == "" {
		return "", errors.New("Spec slug is required")
	}
	if strings.TrimSpace(req.TaskID) == "" {
		return "", errors.New("Task id is required")
	}
	if strings.TrimSpace(req.TaskPath) == "" {
		return "", errors.New("task file path is required")
	}
	if strings.TrimSpace(req.TaskContent) == "" {
		return "", errors.New("task file content is required")
	}
	if req.Context.OmittedPriorFiles < 0 {
		return "", errors.New("omitted prior file count must not be negative")
	}
	var builder strings.Builder
	builder.WriteString("You are the Roundfix child Agent for one Spec Task.\n\n")
	builder.WriteString(fmt.Sprintf("Spec: %s\n", req.SpecSlug))
	builder.WriteString(fmt.Sprintf("Task: %s\n", req.TaskID))
	builder.WriteString(fmt.Sprintf("Task file: %s\n\n", req.TaskPath))
	builder.WriteString(taskExecutionInvariants)
	writeSpecContextBundle(&builder, req.Context)
	builder.WriteString("\nTask file content, verbatim:\n\n")
	builder.WriteString(req.TaskContent)
	return builder.String(), nil
}

func writeSpecContextBundle(builder *strings.Builder, bundle SpecContextBundle) {
	if !hasSpecContextBundle(bundle) {
		return
	}
	builder.WriteString("\nSpec Context Bundle:\n")
	writeNamedPath(builder, "PRD", bundle.PRD)
	writeNamedPath(builder, "TechSpec", bundle.TechSpec)
	writeNamedPath(builder, "Task Graph", bundle.TaskGraph)
	writePathList(builder, "Instructions", bundle.Instructions)
	writePathList(builder, "Interfaces", bundle.Interfaces)
	if len(bundle.PriorChangedFiles) == 0 {
		builder.WriteString("- Prior changed files: none\n")
	} else {
		writePathList(builder, "Prior changed files", bundle.PriorChangedFiles)
	}
	builder.WriteString(fmt.Sprintf("- Omitted prior files: %d\n", bundle.OmittedPriorFiles))
}

func hasSpecContextBundle(bundle SpecContextBundle) bool {
	return strings.TrimSpace(bundle.PRD) != "" ||
		strings.TrimSpace(bundle.TechSpec) != "" ||
		strings.TrimSpace(bundle.TaskGraph) != "" ||
		len(bundle.Instructions) > 0 ||
		len(bundle.Interfaces) > 0 ||
		len(bundle.PriorChangedFiles) > 0 ||
		bundle.OmittedPriorFiles > 0
}

func writeNamedPath(builder *strings.Builder, label string, path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	builder.WriteString(fmt.Sprintf("- %s: %s\n", label, path))
}

func writePathList(builder *strings.Builder, label string, paths []string) {
	if len(paths) == 0 {
		return
	}
	builder.WriteString(fmt.Sprintf("- %s:\n", label))
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		builder.WriteString(fmt.Sprintf("  - %s\n", path))
	}
}

// QAPromptRequest carries the plain-string inputs for one Spec QA gate
// prompt. SpecSlug, SpecDir, and PRDPath name the Spec and are required.
// RunBranch, TargetBranch, and UserCheckout state where the gate runs and
// where the Spec's work lands; each is optional, so a Run that recorded no
// target branch still produces a usable prompt. PullRequest is the resolved
// Open Pull Request fact and is empty when the lookup completed and found
// none. PullRequestResolved reports whether the lookup ran at all: a failed or
// unreadable lookup leaves PullRequest empty too, and only this flag separates
// a proven absence from an unknown one. PreviousReportPath and
// PreviousReportHead jointly identify the previous QA Report and the head it
// observed; both stay empty when the Spec has no previous report. Inputs stay
// plain strings so the builders never depend on the Spec parser or any
// store/daemon package.
type QAPromptRequest struct {
	SpecSlug            string
	SpecDir             string
	PRDPath             string
	Context             SpecContextBundle
	PreviousReportPath  string
	PreviousReportHead  string
	RunBranch           string
	TargetBranch        string
	UserCheckout        string
	PullRequest         string
	PullRequestResolved bool
}

// BuildQAPrompt builds the prompt for one Spec QA gate: the Spec identity,
// the checkout facts, and the QA contract mirroring qa-gate.
func BuildQAPrompt(req QAPromptRequest) (string, error) {
	if strings.TrimSpace(req.SpecSlug) == "" {
		return "", errors.New("Spec slug is required")
	}
	if strings.TrimSpace(req.SpecDir) == "" {
		return "", errors.New("Spec directory is required")
	}
	if strings.TrimSpace(req.PRDPath) == "" {
		return "", errors.New("PRD path is required")
	}
	if req.Context.OmittedPriorFiles < 0 {
		return "", errors.New("omitted prior file count must not be negative")
	}
	previousReportPath := strings.TrimSpace(req.PreviousReportPath)
	previousReportHead := strings.TrimSpace(req.PreviousReportHead)
	if previousReportPath == "" && previousReportHead != "" {
		return "", errors.New("previous QA Report path is required when its head is provided")
	}
	if previousReportPath != "" && previousReportHead == "" {
		return "", errors.New("previous QA Report head is required when its path is provided")
	}
	var builder strings.Builder
	builder.WriteString("You are the Roundfix child Agent for one Spec QA gate.\n\n")
	builder.WriteString(fmt.Sprintf("Spec: %s\n", req.SpecSlug))
	builder.WriteString(fmt.Sprintf("Spec directory: %s\n", req.SpecDir))
	builder.WriteString(fmt.Sprintf("PRD: %s\n", req.PRDPath))
	writeQACheckoutFacts(&builder, req)
	writePreviousQAReportIdentity(&builder, previousReportPath, previousReportHead)
	writeSpecContextBundle(&builder, req.Context)
	builder.WriteString("\n")
	builder.WriteString(qaGateContract)
	return builder.String(), nil
}

func writePreviousQAReportIdentity(builder *strings.Builder, path string, head string) {
	if path == "" {
		builder.WriteString("Previous QA Report: none exists for this Spec.\n")
		return
	}
	builder.WriteString(fmt.Sprintf("Previous QA Report: %s\n", path))
	builder.WriteString(fmt.Sprintf("Previous QA Report head: %s\n", head))
}

// writeQACheckoutFacts states where the QA gate runs and where the Spec's
// work lands. The Run Worktree sits on a per-Run branch that is never
// pushed, so anything keyed by this checkout's branch — a Pull Request
// among them — resolves nothing; naming the Spec target branch is what
// makes the difference visible instead of reading as an absent Pull
// Request. Checkout facts are omitted when the Run recorded no value for
// them; the Pull Request fact is always explicit so the Agent knows whether
// those journeys are reachable.
func writeQACheckoutFacts(builder *strings.Builder, req QAPromptRequest) {
	if branch := strings.TrimSpace(req.RunBranch); branch != "" {
		builder.WriteString(fmt.Sprintf("Run Worktree branch: %s (this checkout only — a per-Run branch that is never pushed and has no Pull Request of its own)\n", branch))
	}
	if branch := strings.TrimSpace(req.TargetBranch); branch != "" {
		builder.WriteString(fmt.Sprintf("Spec target branch: %s (the user branch this Spec's commits land on; any Pull Request for this Spec is open on this branch, never on the Run Worktree branch)\n", branch))
	}
	if root := strings.TrimSpace(req.UserCheckout); root != "" {
		builder.WriteString(fmt.Sprintf("User checkout: %s (the user's repository root this Run Worktree was created from)\n", root))
	}
	if pullRequest := strings.TrimSpace(req.PullRequest); pullRequest != "" {
		builder.WriteString(fmt.Sprintf("Pull Request: %s\n", pullRequest))
		return
	}
	if !req.PullRequestResolved {
		builder.WriteString("Pull Request: could not be resolved; Pull Request journeys are environment-blocked and their absence is unproven — do not record a confirmed absence.\n")
		return
	}
	builder.WriteString("Pull Request: none open; record each Pull Request journey as blocked (environment: no open Pull Request) and name the Pull Request row in its provenance. That row alone never prevents a qualifying declared partial.\n")
}
