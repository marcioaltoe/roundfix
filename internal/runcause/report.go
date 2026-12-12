package runcause

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"roundfix/internal/preflight"
	"roundfix/internal/runevent"
	"roundfix/internal/spec"
	"roundfix/internal/store"
)

// Reader is the report's read-only Run Database boundary.
type Reader interface {
	ListRuns(context.Context, store.ListRunsQuery) ([]store.Run, error)
	RunEventsOfKinds(context.Context, string, ...runevent.Kind) ([]store.JournalEvent, error)
}

type Request struct {
	// AttemptsOnly projects failed attempts without reading graphs or archive history.
	AttemptsOnly           bool
	Reader                 Reader
	RepositoryRoot         string
	SpecsRoot, ArchiveRoot string
	PushRemote             string
	HomeDir                string // Loaded user home for resolving a Run's Artifact Root.
	Since, Until           time.Time
}

type Window struct {
	Since *string `json:"since"`
	Until *string `json:"until"`
}

// Match identifies a Secret Match by location and kind, never by value.
type Match struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Kind string `json:"kind"`
}

type Item struct {
	Kind      string  `json:"kind"`
	Spec      string  `json:"spec"`
	Task      string  `json:"task"`
	RunID     string  `json:"run_id"`
	Attempt   *int    `json:"attempt"`
	Check     string  `json:"check"`
	Class     string  `json:"class"`
	Signature *string `json:"signature"`
	Evidence  *string `json:"evidence"`
	Matches   []Match `json:"matches"`
}

type TaskCounts struct {
	Spec           string `json:"spec"`
	Task           string `json:"task"`
	QA             bool   `json:"qa"`
	Corrective     *bool  `json:"corrective"`
	VerdictsPassed int    `json:"verdicts_passed"`
	VerdictsFailed int    `json:"verdicts_failed"`
	FeedbackRounds int    `json:"feedback_rounds"`
	Runs           int    `json:"runs"`
}

type Report struct {
	Schema           string         `json:"schema"`
	Window           Window         `json:"window"`
	SignaturesSHA256 string         `json:"signatures_sha256"`
	Runs             int            `json:"runs"`
	Items            []Item         `json:"items"`
	Tasks            []TaskCounts   `json:"tasks"`
	Summary          map[string]int `json:"summary"`
	SpecsNotFound    []string       `json:"specs_not_found"`
	ArchivedSpecs    []ArchivedSpec `json:"archived_specs,omitempty"`
}

// ArchivedSpec preserves disposition when source history is unavailable.
type ArchivedSpec struct {
	Spec            string                  `json:"spec"`
	Disposition     spec.ArchiveDisposition `json:"disposition"`
	SourceAvailable bool                    `json:"source_available"`
}

func date(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.UTC().Format(time.DateOnly)
	return &s
}

// Summarize recomputes every count from items; unclassified is never a class.
func (t Table) Summarize(items []Item) map[string]int {
	summary := map[string]int{"unclassified": 0, "items": len(items), "classified": 0, "repository_knowledge": 0}
	for _, class := range t.Classes {
		summary[class] = 0
	}
	for _, item := range items {
		summary[item.Class]++
		if slices.Contains(t.Classes, item.Class) {
			summary["classified"]++
		}
		if slices.Contains(t.RepositoryKnowledge, item.Class) {
			summary["repository_knowledge"]++
		}
	}
	return summary
}

// Build joins terminal Spec Runs, failed attempts and historical graph nodes.
// A nil Reader means an absent database, producing the same empty document.
func Build(ctx context.Context, t Table, req Request) (Report, error) {
	report := Report{Schema: "roundfix/runs-causes/v1", Window: Window{date(req.Since), date(req.Until)}, SignaturesSHA256: t.SHA256, Items: []Item{}, Tasks: []TaskCounts{}, SpecsNotFound: []string{}}
	report.Summary = t.Summarize(report.Items)
	if req.Reader == nil {
		return report, nil
	}
	runs, err := req.Reader.ListRuns(ctx, store.ListRunsQuery{RepositoryRoot: req.RepositoryRoot, States: store.StatesTerminal})
	if err != nil {
		return Report{}, fmt.Errorf("list cause Runs: %w", err)
	}
	sort.Slice(runs, func(i, j int) bool {
		if runs[i].CreatedAt.Equal(runs[j].CreatedAt) {
			return runs[i].ID < runs[j].ID
		}
		return runs[i].CreatedAt.Before(runs[j].CreatedAt)
	})
	tasks := map[string]*TaskCounts{}
	graphs := map[string]*spec.CauseGraph{}
	correctiveSeen := map[string]bool{}
	for _, run := range runs {
		if run.SpecSlug == "" || (!req.Since.IsZero() && run.CreatedAt.Before(req.Since)) || (!req.Until.IsZero() && !run.CreatedAt.Before(req.Until)) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		report.Runs++
		graph, cached := graphs[run.SpecSlug]
		if !cached {
			var archived *ArchivedSpec
			graph, archived, err = findGraph(ctx, req, run.SpecSlug)
			if archived != nil {
				report.ArchivedSpecs = append(report.ArchivedSpecs, *archived)
			}
			if err != nil {
				return Report{}, err
			}
			graphs[run.SpecSlug] = graph
			if graph == nil && archived == nil {
				report.SpecsNotFound = append(report.SpecsNotFound, run.SpecSlug)
			}
		}
		events, err := req.Reader.RunEventsOfKinds(ctx, run.ID, runevent.KindDaemonVerification, runevent.KindDaemonTask)
		if err != nil {
			return Report{}, fmt.Errorf("read cause events for %q: %w", run.ID, err)
		}
		payloads := make([]eventPayload, len(events))
		started := map[string]bool{}
		for i, entry := range events {
			if len(entry.Event.Payload) > 0 {
				if err := json.Unmarshal(entry.Event.Payload, &payloads[i]); err != nil {
					return Report{}, fmt.Errorf("decode cause event %q cursor %d: %w", run.ID, entry.Cursor, err)
				}
			}
			if payloads[i].Task == "" {
				payloads[i].Task = entry.Event.ReviewIssue
			}
			p := payloads[i]
			if entry.Event.Kind == runevent.KindDaemonTask && p.Phase == "started" && p.Task != "" {
				started[p.Task] = true
			}
		}
		for id := range started {
			key := run.SpecSlug + "/" + id
			if tasks[key] == nil {
				counts := &TaskCounts{Spec: run.SpecSlug, Task: id}
				if graph != nil {
					corrective := isCorrective(*graph, id)
					counts.Corrective = &corrective
					counts.QA = id == graph.QATaskID
				}
				tasks[key] = counts
			}
			tasks[key].Runs++
		}
		seenAttempts := map[string]bool{}
		for i, entry := range events {
			p := payloads[i]
			if started[p.Task] {
				counts := tasks[run.SpecSlug+"/"+p.Task]
				if entry.Event.Kind == runevent.KindDaemonVerification {
					if p.Verdict == "passed" {
						counts.VerdictsPassed++
					}
					if p.Verdict == "failed" {
						counts.VerdictsFailed++
					}
				}
				if entry.Event.Kind == runevent.KindDaemonTask && p.Phase == "verification_feedback" {
					counts.FeedbackRounds++
				}
			}
			if entry.Event.Kind == runevent.KindDaemonTask && p.Phase == "secret_scan" {
				locations := make([]string, 0, len(p.Matches))
				for _, match := range p.Matches {
					locations = append(locations, fmt.Sprintf("%s:%d: %s", match.Path, match.Line, match.Kind))
				}
				report.Items = append(report.Items, Item{
					Kind: "secret-scan", Spec: run.SpecSlug, Task: p.Task, RunID: run.ID,
					Attempt: p.Attempt, Check: publicCheck(strings.Join(locations, "; ")),
					Class: "repository-convention", Matches: p.Matches,
				})
				continue
			}
			if entry.Event.Kind != runevent.KindDaemonVerification || (p.Phase != "failed" && p.Verdict != "failed") {
				continue
			}
			attempt := 0
			if p.Attempt != nil {
				attempt = *p.Attempt
			}
			key := p.Task + "/" + strconv.Itoa(attempt)
			if seenAttempts[key] {
				continue
			}
			seenAttempts[key] = true
			if p.Command == runevent.SettlementCheckSecretScan {
				continue
			}
			check := p.Command
			if check == "" {
				check = strings.Join(p.Commands, "\n")
			}
			diagnostic, err := diagnosticTail(run, req.HomeDir, p.DiagnosticPath, t.DiagnosticTailBytes)
			if err != nil {
				return Report{}, err
			}
			item := Item{Kind: "verification", Spec: run.SpecSlug, Task: p.Task, RunID: run.ID, Attempt: &attempt, Check: publicCheck(check)}
			item.Class, item.Signature, item.Evidence = classifyItem(t, Evidence{Diagnostic: diagnostic, Command: check})
			report.Items = append(report.Items, item)
		}
		ids := make([]string, 0, len(started))
		for id := range started {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool {
			if taskNumber(ids[i]) == taskNumber(ids[j]) {
				return ids[i] < ids[j]
			}
			return taskNumber(ids[i]) < taskNumber(ids[j])
		})
		for _, id := range ids {
			key := run.SpecSlug + "/" + id
			if graph == nil || !isCorrective(*graph, id) || correctiveSeen[key] {
				continue
			}
			correctiveSeen[key] = true
			text, err := graph.CauseTaskText(id, t.TaskTextBytes)
			if err != nil {
				return Report{}, err
			}
			item := Item{Kind: "corrective", Spec: run.SpecSlug, Task: id, RunID: run.ID, Check: t.Trigger(text)}
			item.Class, item.Signature, item.Evidence = classifyItem(t, Evidence{Task: text})
			report.Items = append(report.Items, item)
		}
	}
	keys := make([]string, 0, len(tasks))
	for key := range tasks {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		report.Tasks = append(report.Tasks, *tasks[key])
	}
	sort.Strings(report.SpecsNotFound)
	report.Summary = t.Summarize(report.Items)
	return report, nil
}

type eventPayload struct {
	Task           string   `json:"task"`
	Phase          string   `json:"phase"`
	Verdict        string   `json:"verdict"`
	Attempt        *int     `json:"attempt"`
	Command        string   `json:"command"`
	Commands       []string `json:"commands"`
	DiagnosticPath string   `json:"diagnostic_path"`
	Matches        []Match  `json:"matches"`
}

func classifyItem(t Table, e Evidence) (string, *string, *string) {
	class, signature, source := t.Classify(e)
	if signature == "" {
		return class, nil, nil
	}
	return class, &signature, &source
}

func findGraph(ctx context.Context, req Request, slug string) (*spec.CauseGraph, *ArchivedSpec, error) {
	if req.AttemptsOnly {
		return nil, nil, nil
	}
	for _, root := range []string{req.SpecsRoot, req.ArchiveRoot} {
		if root == "" {
			continue
		}
		graph, err := spec.ReadCauseGraph(root, slug)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("read cause graph %q: %w", slug, err)
		}
		return &graph, nil, nil
	}
	archived, err := spec.ReadArchivedSpec(req.ArchiveRoot, slug)
	if errors.Is(err, spec.ErrNotArchived) || errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read cause archive %q: %w", slug, err)
	}
	if archived.Form != spec.ArchivedRecord {
		return nil, nil, nil
	}
	r := archived.Record
	metadata := &ArchivedSpec{Spec: slug, Disposition: r.Disposition}
	git := preflight.ExecGitRunner{}
	// The archive may belong to an external Specs Root's repository.
	// Git resolves that repository from the existing archive directory.
	repository, err := git.RunGit(ctx, req.ArchiveRoot, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, metadata, fmt.Errorf("resolve cause archive repository: %w", err)
	}
	repository = strings.TrimSpace(repository)
	recordPath, err := filepath.Rel(repository, archived.Path)
	if err != nil {
		return nil, metadata, fmt.Errorf("locate cause archive record: %w", err)
	}
	if _, err := spec.EnsureSourceRevision(ctx, repository, req.PushRemote, r, "HEAD", filepath.ToSlash(recordPath)); err != nil {
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		return nil, metadata, nil
	}
	if _, err := git.RunGit(ctx, repository, "cat-file", "-e", r.SourceRevision+"^{commit}"); err != nil {
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		return nil, metadata, nil
	}
	metadata.SourceAvailable = true
	graph, err := spec.ReadCauseGraphAt(r.Source, slug, func(file string) ([]byte, error) {
		entry, err := git.RunGit(ctx, repository, "ls-tree", r.SourceRevision, "--", file)
		if err != nil {
			return nil, err
		}
		// Historical evidence follows the folder reader's regular-file rule.
		if !strings.HasPrefix(entry, "100644 blob ") && !strings.HasPrefix(entry, "100755 blob ") {
			return nil, os.ErrNotExist
		}
		content, err := git.RunGit(ctx, repository, "show", r.SourceRevision+":"+file)
		return []byte(content), err
	})
	if err != nil {
		return nil, metadata, err
	}
	return &graph, metadata, nil
}

func taskNumber(id string) int {
	if !strings.HasPrefix(id, "task_") {
		return -1
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, "task_"))
	if err != nil {
		return -1
	}
	return n
}

// CorrectiveTasks lists graph members numbered above the QA gate, in Task order.
// It uses the same rule as the causes report without changing its classification.
func CorrectiveTasks(graph spec.CauseGraph) []string {
	var tasks []string
	for id := range graph.Tasks {
		if isCorrective(graph, id) {
			tasks = append(tasks, id)
		}
	}
	slices.SortFunc(tasks, func(a, b string) int {
		if n := taskNumber(a) - taskNumber(b); n != 0 {
			return n
		}
		return strings.Compare(a, b)
	})
	return tasks
}

func isCorrective(g spec.CauseGraph, id string) bool {
	_, member := g.Tasks[id]
	return member && g.QATaskID != "" && taskNumber(g.QATaskID) >= 0 && taskNumber(id) > taskNumber(g.QATaskID)
}

// diagnosticTail checks every path component with Lstat. Neither a leaf link
// nor a linked parent can turn external content into diagnostic evidence.
// Inputs come from the Run Database row, recorded repositories' Git metadata,
// and the loaded home. The resolved root and diagnostic text stay inside the
// classifier's evidence read; no diagnostic text, path or key enters stdout or
// JSON. This read creates, writes and removes nothing.
func diagnosticTail(run store.Run, homeDir, path string, limit int64) (string, error) {
	text, _, err := ReadDiagnosticTail(run, homeDir, path, limit)
	return text, err
}

// pathComponents lists every prefix of clean below its volume root, so each
// component is inspected on its own: /a/b gives /a and /a/b, and C:\a\b
// gives C:\a and C:\a\b.
func pathComponents(clean, volume string, separator byte) []string {
	rest := strings.TrimPrefix(clean[len(volume):], string(separator))
	var components []string
	current := volume
	for _, part := range strings.Split(rest, string(separator)) {
		if part == "" {
			continue
		}
		current += string(separator) + part
		components = append(components, current)
	}
	return components
}

// ReadDiagnosticTail reads at most the last limit bytes of a Verification
// diagnostic the Run wrote under its own artifact directory. found is false,
// with no error, when the path is outside that directory, crosses a symbolic
// link, is not a regular file or no longer exists, so a FIFO or a device never
// blocks the reader and a large log is never read whole.
func ReadDiagnosticTail(run store.Run, homeDir, path string, limit int64) (text string, found bool, err error) {
	if path == "" || limit <= 0 {
		return "", false, nil
	}
	repository := run.RepositoryRoot
	if repository == "" {
		repository = run.GitRoot
	}
	artifactRoot, err := store.ResolveRunArtifactRoot(store.ArtifactRootRun{
		ID: run.ID, GitRoot: run.GitRoot, Repository: repository,
		ArtifactDir: strings.TrimSpace(run.ArtifactDir),
	}, homeDir)
	if err != nil {
		if errors.Is(err, store.ErrUnsafeRunID) || errors.Is(err, store.ErrArtifactRootUnresolved) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("resolve Artifact Root of Run %q: %w", run.ID, err)
	}
	root := filepath.Join(artifactRoot, "runs", run.ID)
	if !filepath.IsAbs(path) {
		return "", false, nil
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false, nil
	}
	clean := filepath.Clean(path)
	for _, current := range pathComponents(clean, filepath.VolumeName(clean), filepath.Separator) {
		info, err := os.Lstat(current)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return "", false, nil
		}
		if current == clean && !info.Mode().IsRegular() {
			return "", false, nil
		}
	}
	// The open never waits for a writer, so a FIFO swapped in after the
	// checks above is refused by the descriptor check below.
	file, err := openDiagnostic(clean)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("open Verification diagnostic: %w", err)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return "", false, fmt.Errorf("stat Verification diagnostic: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", false, nil
	}
	if _, err = file.Seek(max(0, info.Size()-limit), io.SeekStart); err != nil {
		return "", false, fmt.Errorf("seek Verification diagnostic tail: %w", err)
	}
	data, err := io.ReadAll(io.LimitReader(file, limit))
	if err != nil {
		return "", false, fmt.Errorf("read Verification diagnostic tail: %w", err)
	}
	return string(data), true, nil
}

// The check remains useful without exporting absolute paths or credentials
// embedded in a Verification command. Classification uses the original text.
var checkCredentialAssignment = regexp.MustCompile(`(?i)([a-z0-9_]*(?:key|token|password|secret)\s*=\s*)(?:"[^"]*"|'[^']*'|[^\s;]+)`)
var checkCredentialFlag = regexp.MustCompile(`(?i)(--(?:api-key|token|password|secret)(?:=|\s+))(?:"[^"]*"|'[^']*'|[^\s;]+)`)
var checkAbsolutePath = regexp.MustCompile(`(^|[\s="'(])(/[^\s"'<>;]*)`)

func publicCheck(command string) string {
	command = checkCredentialAssignment.ReplaceAllString(command, "${1}[redacted]")
	command = checkCredentialFlag.ReplaceAllString(command, "${1}[redacted]")
	return checkAbsolutePath.ReplaceAllString(command, "${1}[path]")
}
