package speccheck

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"roundfix/internal/baseline"
	"roundfix/internal/spec"
	"roundfix/internal/worktree"
)

const (
	DetectorMechanicalAuthPaths         = "authorization bounded paths"
	DetectorMechanicalConsequentOrder   = "consequent-fix commit order"
	DetectorMechanicalReportShape       = "QA Report structure"
	DetectorMechanicalEvidencePath      = "QA evidence paths"
	MechanicalSkipEarlierRunTaskCommits = "Task commits of earlier Runs"

	CodeMechanicalAuthPaths       = "QA-AUTH-PATHS"
	CodeMechanicalConsequentOrder = "QA-CONSEQUENT-ORDER"
	CodeMechanicalReportShape     = "QA-REPORT-SHAPE"
	CodeMechanicalEvidencePath    = "QA-EVIDENCE-PATH"

	blockedCauseLiteral = " — waits on "
)

// MechanicalRequest names the written declarations and observable repository
// facts available to one pre-QA mechanical pass. Empty optional inputs are
// recorded as MechanicalSkips; unreadable authorization evidence is an
// unresolved audit input and cannot become a pass.
type MechanicalRequest struct {
	RepoRoot                string
	AuthorizationPath       string
	AuthorizationReference  MechanicalAuthorizationReference
	ConsumingSpec           string
	DeliveryTargetRevision  string
	TaskCommits             []MechanicalTaskCommit
	TaskCommitsFromRunStart bool
	ConsequentFixes         []ConsequentFixDeclaration
	ReportPath              string
	TaskRepairPaths         []string
	AssignedRepairs         []AssignedRepair
	Precondition            GatePreconditionResult
}

// MechanicalAuthorizationReference is the exact authorization citation the
// constraint reader selected, together with the separate repositories used to
// read that record and audit the project delivery.
type MechanicalAuthorizationReference struct {
	Path     string
	Location spec.AuthorizationLocation
}

// AssignedRepair is one exact replacement the gate's Task requires. Path must
// also appear in TaskRepairPaths; Before and After make the operation and its
// verification deterministic instead of asking the mechanical stage to
// interpret prose.
type AssignedRepair struct {
	ID     string
	Path   string
	Before string
	After  string
}

// PerformedRepair records an assigned repair whose write was independently
// read back and verified. WriteMechanicalResult makes this audit trail visible
// in the seeded QA Report.
type PerformedRepair struct {
	ID   string
	Path string
}

// RepairFailure records assigned work the gate could not safely perform or
// verify. It is deliberately not a MechanicalFinding: findings remain
// observations for work the Task did not assign.
type RepairFailure struct {
	ID     string
	Path   string
	Detail string
}

// GatePreconditionCheck names the check a QA gate runs before it builds its
// matrix: the Spec's own strict Spec Consistency Check. One name covers every
// refusal that check produces, because the finding codes recorded beside it
// are what identify the detector that refused.
const GatePreconditionCheck = "spec check --strict"

// GatePreconditionResult separates contradictions that stop a QA gate from
// written inputs the gate itself is assigned to repair. Inputs remain visible
// so the gate can act on them; they are not silently discarded to get green.
type GatePreconditionResult struct {
	Findings []Finding
	Inputs   []Finding
	Blocking bool
}

// GatePrecondition classifies one ordinary Spec Consistency Check result for
// the Spec's own QA gate. Only an undocumented emitted token selected by that
// same Spec's complete Vocabulary Contract becomes gate input. All other
// findings keep their ordinary blocking behavior, and the source Result is not
// mutated.
func GatePrecondition(checked Result) GatePreconditionResult {
	precondition := GatePreconditionResult{
		Findings: []Finding{},
		Inputs:   []Finding{},
	}
	for _, finding := range checked.Findings {
		if finding.Code == CodeVocabularyUndocumented &&
			finding.declaredVocabularySpec != "" &&
			finding.declaredVocabularySpec == checked.Slug {
			precondition.Inputs = append(precondition.Inputs, finding)
			continue
		}
		precondition.Findings = append(precondition.Findings, finding)
	}
	precondition.Blocking = len(precondition.Findings) > 0
	return precondition
}

// PreconditionRefusal derives the audit record of a QA gate stop: the check
// that refused and, from the same strict Spec Consistency Check result the
// gate already classified, every code and sentence behind the refusal. The
// result of that check is read where it is produced rather than re-parsed from
// its rendered text, so a reworded line cannot change what the report records.
//
// A gate whose precondition did not block refuses nothing, which the second
// return separates from a refusal whose cause carries no name. That one is
// still recorded: a refusal the gate cannot write is the deadlock the refusal
// report exists to end.
func PreconditionRefusal(precondition GatePreconditionResult) (spec.PreconditionRefusal, bool) {
	if !precondition.Blocking {
		return spec.PreconditionRefusal{}, false
	}
	reasons := make([]string, 0, len(precondition.Findings))
	recorded := make(map[string]bool, len(precondition.Findings))
	for _, finding := range precondition.Findings {
		// Every distinct cause is kept, because the reason is the only record
		// of why the gate stopped; a repeat of one adds nothing to read.
		reason := RefusalReason(finding)
		if reason == "" || recorded[reason] {
			continue
		}
		recorded[reason] = true
		reasons = append(reasons, reason)
	}
	return spec.PreconditionRefusal{
		CheckName: GatePreconditionCheck,
		Reason:    strings.Join(reasons, "; "),
	}, true
}

// RefusalReason renders one refusing finding as its durable code
// followed by the sentence that explains it. The code leads because it is the
// name a later reader and detector share; the sentence beside it may be
// reworded, the code may not. A finding that names only one of the two is
// recorded by that one alone rather than by an empty label.
func RefusalReason(finding Finding) string {
	code := collapseRefusalText(finding.Code)
	summary := collapseRefusalText(finding.Summary)
	switch {
	case code == "":
		return summary
	case summary == "":
		return code
	default:
		return code + ": " + summary
	}
}

// collapseRefusalText folds one authored value onto a single line so a joined
// reason stays one frontmatter value in the report it is written into.
func collapseRefusalText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// MechanicalTaskCommit associates the Daemon-owned Task commit with its Task
// declaration. TaskFile is the one always-allowed progress artifact.
type MechanicalTaskCommit struct {
	TaskID   string
	SHA      string
	TaskFile string
}

// ConsequentFixDeclaration is the written relationship between a corrective
// commit and the commit that caused it.
type ConsequentFixDeclaration struct {
	File        string
	Line        int
	RowHint     string
	CauseCommit string
	FixCommit   string
}

// MechanicalAuthorization reads the Tooling authority declaration from one
// PRD and returns the authorization reference selected by the constraint
// reader plus its exact bounded paths. An absent declaration or artifact is
// represented by empty values so the mechanical detector can record the
// corresponding presence-aware skip. A claim that cannot identify exactly one
// authorization record is refused before it can become that skip.
func MechanicalAuthorization(repoRoot, prdPath string) (string, []string, error) {
	reference, paths, err := mechanicalAuthorizationReference(repoRoot, prdPath)
	return reference.Path, paths, err
}

// ResolveMechanicalAuthorization carries the constraint reader's selected
// citation into the mechanical request. The record location belongs to the
// Spec repository; the delivery target belongs to the project repository.
func ResolveMechanicalAuthorization(
	ctx context.Context,
	projectRepoRoot string,
	prdPath string,
	deliveryTarget string,
) (MechanicalAuthorizationReference, []string, error) {
	reference, paths, err := mechanicalAuthorizationReference(projectRepoRoot, prdPath)
	if err != nil || reference.Path == "" {
		return MechanicalAuthorizationReference{Path: reference.Path}, paths, err
	}
	location, err := resolveMechanicalAuthorizationLocation(ctx, projectRepoRoot, deliveryTarget, reference)
	if err != nil {
		return MechanicalAuthorizationReference{Path: reference.Path}, paths, err
	}
	return MechanicalAuthorizationReference{Path: reference.Path, Location: location}, paths, nil
}

func mechanicalAuthorizationReference(repoRoot, prdPath string) (authorizationReference, []string, error) {
	artifact, present, err := readConstraintArtifact(repoRoot, prdPath)
	if err != nil {
		return authorizationReference{}, nil, err
	}
	if !present {
		return authorizationReference{}, nil, nil
	}
	row, present := artifact.rows[strings.ToLower(constraintTooling)]
	if !present {
		return authorizationReference{}, nil, nil
	}
	if row.Authorization.Ambiguous {
		return authorizationReference{}, nil, fmt.Errorf("resolve mechanical authorization from %s: Tooling authority claim does not identify exactly one authorization record", artifact.displayPath)
	}
	if !row.Authorization.Selected {
		return authorizationReference{}, nil, nil
	}
	reference := row.Authorization.Reference
	content, err := os.ReadFile(reference.ResolvedPath)
	if errors.Is(err, os.ErrNotExist) {
		return reference, nil, nil
	}
	if err != nil {
		return authorizationReference{}, nil, fmt.Errorf("read mechanical authorization %q: %w", reference.ResolvedPath, err)
	}
	declared := parseMechanicalAuthorizationPaths(content)
	paths := make([]string, 0, len(declared))
	for path := range declared {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return reference, paths, nil
}

func resolveMechanicalAuthorizationLocation(
	ctx context.Context,
	projectRepoRoot string,
	deliveryTarget string,
	reference authorizationReference,
) (spec.AuthorizationLocation, error) {
	specRepoRoot, err := mechanicalRepositoryRoot(ctx, reference.ReadRoot)
	if err != nil {
		return spec.AuthorizationLocation{}, fmt.Errorf("resolve mechanical authorization Spec repository: %w", err)
	}
	projectRepoRoot, err = mechanicalRepositoryRoot(ctx, projectRepoRoot)
	if err != nil {
		return spec.AuthorizationLocation{}, fmt.Errorf("resolve mechanical authorization project repository: %w", err)
	}
	sameRepository, err := mechanicalRepositoriesShareHistory(ctx, specRepoRoot, projectRepoRoot)
	if err != nil {
		return spec.AuthorizationLocation{}, fmt.Errorf("compare mechanical authorization repositories: %w", err)
	}
	revision := "HEAD"
	if sameRepository && strings.TrimSpace(deliveryTarget) != "" {
		revision = strings.TrimSpace(deliveryTarget)
	}
	resolvedRevision, available, err := mechanicalResolveCommit(ctx, specRepoRoot, revision)
	if err != nil {
		return spec.AuthorizationLocation{}, err
	}
	if !available {
		return spec.AuthorizationLocation{}, fmt.Errorf("resolve mechanical authorization Spec revision %q: revision is unavailable", revision)
	}
	relativePath, ok := constraintRelativePath(
		canonicalConstraintPath(specRepoRoot),
		canonicalConstraintPath(reference.ResolvedPath),
	)
	if !ok {
		return spec.AuthorizationLocation{}, fmt.Errorf("resolve mechanical authorization record path %q: path is outside the Spec repository", reference.ResolvedPath)
	}
	return spec.AuthorizationLocation{
		SpecRepoRoot:     specRepoRoot,
		SpecRevision:     resolvedRevision,
		SpecRelativePath: relativePath,
		ProjectRepoRoot:  projectRepoRoot,
		DeliveryTarget:   strings.TrimSpace(deliveryTarget),
	}, nil
}

type mechanicalReportRow struct {
	id     string
	status string
	// provenance is the Results table's Provenance cell, empty when the table
	// declares no such column. It names where a row came from, which is what
	// separates a gate's precondition refusal from a measurement that blocked.
	provenance string
	evidence   string
	inputs     []EvidenceInput
	line       int
}

type mechanicalEvidenceRecord struct {
	head      string
	snapshots []EvidenceSnapshot
}

type mechanicalReport struct {
	path                    string
	content                 []byte
	rows                    []mechanicalReportRow
	resultsBreak            *spec.QAResultsBreak
	rowsBlockedEnvironment  int
	rowsBlockedFinding      int
	rowsBlockedDeclared     int
	rowsBlockedPrecondition int
	countLines              map[string]int
	evidenceSnapshots       map[string]mechanicalEvidenceRecord
	evidenceSnapshotsErr    error
	parseError              error
}

var (
	markdownLinkTargetPattern = regexp.MustCompile(`\[[^\]]*\]\(([^)]+)\)`)
	evidencePathPattern       = regexp.MustCompile(`(?:^|[[:space:],;])((?:qa/)?evidence/[A-Za-z0-9._/-]+)`)
	sha256DigestPattern       = regexp.MustCompile(`^[0-9a-f]{64}$`)
	mechanicalRowHeading      = regexp.MustCompile(`^###\s+([A-Za-z0-9._-]+)(?:\s|$)`)
	carriedRowStatusPattern   = regexp.MustCompile(`^carried \(established by: ([^;]+); head: ([^)]+)\)$`)
)

// Carriable reports whether a passing row has only repository inputs, proven
// head provenance, no intersecting changed path, complete snapshots, and byte-identical
// evidence at the current head. It never computes a QA verdict.
func Carriable(
	prior ReportRow,
	head string,
	changed []string,
	established []EvidenceSnapshot,
	current []EvidenceSnapshot,
) bool {
	return carryRefusal(prior, head, changed, established, current) == ""
}

func carryRefusal(prior ReportRow, head string, changed []string, established, current []EvidenceSnapshot) string {
	if prior.Status != "pass" {
		return CarryReasonNotPass
	}
	if strings.TrimSpace(prior.EstablishedBy) == "" || strings.TrimSpace(prior.EstablishedHead) == "" || strings.TrimSpace(head) == "" || !prior.AncestryVerified {
		return CarryReasonEstablishingHeadUnproven
	}
	if len(prior.Inputs) == 0 {
		return CarryReasonNoInputs
	}
	seenRefs := make(map[string]bool, len(prior.Inputs))
	var moved []string
	for _, input := range prior.Inputs {
		ref := cleanMechanicalPath(input.Ref)
		if input.Kind != EvidenceRepositoryPath {
			return CarryReasonNonRepositoryInput
		}
		if ref == "" || ref != input.Ref || seenRefs[ref] {
			return CarryReasonNoEvidenceSnapshot
		}
		seenRefs[ref] = true
		matcher := evidencePathMatcher(ref)
		for _, path := range changed {
			clean := cleanMechanicalPath(path)
			if clean == "" || clean != path || matcher(clean) {
				moved = append(moved, input.Ref)
				break
			}
		}
	}
	if len(moved) > 0 {
		return CarryReasonInputMoved + strings.Join(moved, ", ")
	}
	if len(established) != len(prior.Inputs) || len(current) != len(prior.Inputs) {
		return CarryReasonNoEvidenceSnapshot
	}
	for index, input := range prior.Inputs {
		establishedCount, establishedDigest, establishedOK := evidenceSnapshotPair(established[index], input.Ref)
		currentCount, currentDigest, currentOK := evidenceSnapshotPair(current[index], input.Ref)
		if !establishedOK || !currentOK {
			return CarryReasonNoEvidenceSnapshot
		}
		if establishedCount != currentCount || establishedDigest != currentDigest {
			moved = append(moved, input.Ref)
		}
	}
	if len(moved) > 0 {
		return CarryReasonInputMoved + strings.Join(moved, ", ")
	}
	matchers := make([]func(string) bool, len(prior.Inputs))
	for index := range prior.Inputs {
		matchers[index] = evidencePathMatcher(prior.Inputs[index].Ref)
	}
	for _, path := range prior.EvidencePaths {
		clean := cleanMechanicalPath(path)
		if clean == "" || clean != path {
			return CarryReasonEvidenceDiffers
		}
		covered := false
		for index := range prior.Inputs {
			if matchers[index](clean) && evidenceSnapshotContains(current[index], clean) {
				covered = true
				break
			}
		}
		if !covered {
			return CarryReasonEvidenceDiffers
		}
	}
	return ""
}

func validEvidenceSnapshot(snapshot EvidenceSnapshot, ref string) bool {
	if snapshot.Ref != ref || len(snapshot.Files) == 0 {
		return false
	}
	matcher := evidencePathMatcher(ref)
	previous := ""
	for _, file := range snapshot.Files {
		clean := cleanMechanicalPath(file.Path)
		if clean == "" || clean != file.Path || clean <= previous ||
			!matcher(clean) || !sha256DigestPattern.MatchString(file.SHA256) {
			return false
		}
		previous = clean
	}
	return true
}

// evidenceInputDigest hashes the sorted h1 summary without changing the caller's files.
func evidenceInputDigest(files []EvidenceFile) (string, bool) {
	ordered := append([]EvidenceFile(nil), files...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	summary := sha256.New()
	for _, file := range ordered {
		if strings.Contains(file.Path, "\n") {
			return "", false
		}
		fmt.Fprintf(summary, "%s  %s\n", file.SHA256, file.Path)
	}
	return fmt.Sprintf("%x", summary.Sum(nil)), true
}

func evidenceSnapshotPair(snapshot EvidenceSnapshot, ref string) (count int, digest string, ok bool) {
	if snapshot.Ref != ref {
		return 0, "", false
	}
	if len(snapshot.Files) > 0 {
		if snapshot.Count != 0 || snapshot.SHA256 != "" || !validEvidenceSnapshot(snapshot, ref) {
			return 0, "", false
		}
		digest, ok = evidenceInputDigest(snapshot.Files)
		return len(snapshot.Files), digest, ok
	}
	return snapshot.Count, snapshot.SHA256, snapshot.Count >= 1 && sha256DigestPattern.MatchString(snapshot.SHA256)
}

func evidenceSnapshotContains(snapshot EvidenceSnapshot, path string) bool {
	for _, file := range snapshot.Files {
		if file.Path == path {
			return true
		}
	}
	return false
}

// evidencePathMatcher compiles one ref into a reusable matcher. A literal ref
// compares by equality; a glob ref compiles its pattern once.
func evidencePathMatcher(ref string) func(string) bool {
	if !strings.ContainsAny(ref, "*?") {
		return func(candidate string) bool { return ref == candidate }
	}
	compiled := regexp.MustCompile("(?s)" + evidenceGlobPattern(ref))
	return compiled.MatchString
}

func evidenceGlobPattern(ref string) string {
	runes := []rune(ref)
	var pattern strings.Builder
	pattern.WriteByte('^')
	for index := 0; index < len(runes); index++ {
		switch runes[index] {
		case '*':
			if index+1 < len(runes) && runes[index+1] == '*' {
				index++
				if index+1 < len(runes) && runes[index+1] == '/' {
					index++
					pattern.WriteString(`(?:.*/)?`)
				} else {
					pattern.WriteString(`.*`)
				}
			} else {
				pattern.WriteString(`[^/]*`)
			}
		case '?':
			pattern.WriteString(`[^/]`)
		default:
			pattern.WriteString(regexp.QuoteMeta(string(runes[index])))
		}
	}
	pattern.WriteByte('$')
	return pattern.String()
}

// RunMechanicalStage performs and verifies explicitly assigned repairs, then
// evaluates every detector and returns all findings in one pass. Repairs may
// write only exact TaskRepairPaths. The stage writes no report and settles no
// Task.
func RunMechanicalStage(ctx context.Context, request MechanicalRequest) (MechanicalResult, error) {
	result := MechanicalResult{
		Findings:           []MechanicalFinding{},
		AuthorizationReads: []MechanicalAuthorizationRead{},
		Performed:          []PerformedRepair{},
		RepairFailures:     []RepairFailure{},
		Carried:            []CarriedRow{},
		Blocked:            []BlockedRow{},
		Skips:              []MechanicalSkip{},
	}
	addGatePreconditionFindings(&result, request.Precondition)
	// The refusal travels with the result so the report writer never has to
	// reconstruct why the gate stopped from the findings it happens to carry.
	result.PreconditionRefusal, result.PreconditionRefused = PreconditionRefusal(request.Precondition)
	repoRoot := filepath.Clean(request.RepoRoot)
	if strings.TrimSpace(request.RepoRoot) == "" {
		return result, errors.New("run mechanical stage: repository root is empty")
	}
	if err := performAssignedRepairs(&result, repoRoot, request.TaskRepairPaths, request.AssignedRepairs); err != nil {
		return result, err
	}

	if err := detectMechanicalAuthPaths(ctx, &result, repoRoot, request); err != nil {
		return result, err
	}
	if err := detectMechanicalConsequentOrder(ctx, &result, repoRoot, request.ConsequentFixes); err != nil {
		return result, err
	}
	reportPath, err := newestMechanicalReportPath(repoRoot, request.ReportPath)
	if err != nil {
		return result, err
	}
	report, present, err := loadMechanicalReport(repoRoot, reportPath)
	if err != nil {
		return result, err
	}
	if !present {
		missing := reportPath
		if strings.TrimSpace(missing) == "" {
			missing = "QA Report"
		}
		addMechanicalSkip(&result, DetectorMechanicalReportShape, missing)
		addMechanicalSkip(&result, DetectorMechanicalEvidencePath, missing)
	} else {
		detectMechanicalReportShape(&result, report)
		detectMechanicalEvidencePaths(&result, repoRoot, report)
		if err := detectMechanicalEvidenceScratchState(ctx, &result, repoRoot, report); err != nil {
			return result, err
		}
		if report.evidenceSnapshotsErr != nil {
			addMechanicalSkip(&result, DetectorMechanicalReportShape, "evidence_snapshots")
		}
		currentHead, headErr := mechanicalHead(ctx, repoRoot)
		if headErr != nil {
			return result, headErr
		}
		result.Carried, result.Dispositions, err = resolveCarriedRows(ctx, repoRoot, report, currentHead)
		if err != nil {
			return result, err
		}
	}

	materializeBlockedRows(&result, report.rows)
	result.Blocking = mechanicalResultBlocksMatrix(result, report.rows)
	return result, nil
}

func addGatePreconditionFindings(result *MechanicalResult, precondition GatePreconditionResult) {
	for _, finding := range precondition.Findings {
		mechanical := MechanicalFinding{
			Code:   finding.Code,
			Detail: finding.Summary,
			Fix:    finding.Fix,
		}
		if len(finding.Where) > 0 {
			mechanical.File = finding.Where[0].Path
			mechanical.Line = finding.Where[0].Line
		}
		addMechanicalFinding(result, mechanical)
	}
}

type preparedRepairPath struct {
	resolved string
	content  []byte
	mode     os.FileMode
}

func performAssignedRepairs(result *MechanicalResult, repoRoot string, taskPaths []string, repairs []AssignedRepair) error {
	if len(repairs) == 0 {
		return nil
	}

	allowed := make(map[string]bool, len(taskPaths))
	for _, taskPath := range taskPaths {
		clean := cleanMechanicalPath(taskPath)
		if clean != "" && clean == taskPath {
			allowed[clean] = true
		}
	}

	prepared := make(map[string]preparedRepairPath)
	applied := make([]PerformedRepair, 0, len(repairs))
	seenIDs := make(map[string]bool, len(repairs))
	for _, repair := range repairs {
		id := strings.TrimSpace(repair.ID)
		path := cleanMechanicalPath(repair.Path)
		failure := RepairFailure{ID: id, Path: repair.Path}
		switch {
		case id == "":
			failure.Detail = "assigned repair has no stable identifier and was not performed"
			addRepairFailure(result, failure)
			continue
		case seenIDs[id]:
			failure.Detail = fmt.Sprintf("assigned repair %s repeats an identifier and was not performed", id)
			addRepairFailure(result, failure)
			continue
		}
		seenIDs[id] = true

		if path == "" || path != repair.Path || !allowed[path] {
			failure.Detail = fmt.Sprintf("assigned repair %s names %q outside the Task-named repair paths", id, repair.Path)
			addRepairFailure(result, failure)
			continue
		}
		if repair.Before == "" || repair.Before == repair.After {
			failure.Detail = fmt.Sprintf("assigned repair %s has no deterministic before/after change and was not performed", id)
			addRepairFailure(result, failure)
			continue
		}

		state, loaded := prepared[path]
		if !loaded {
			resolved, ok := resolveRepositoryPath(repoRoot, path)
			if !ok {
				failure.Detail = fmt.Sprintf("assigned repair %s names invalid repository path %q", id, repair.Path)
				addRepairFailure(result, failure)
				continue
			}
			info, err := os.Lstat(resolved)
			if errors.Is(err, os.ErrNotExist) {
				failure.Detail = fmt.Sprintf("assigned repair %s path %s does not exist and was not performed", id, path)
				addRepairFailure(result, failure)
				continue
			}
			if err != nil {
				return fmt.Errorf("inspect assigned repair path %q: %w", resolved, err)
			}
			if !info.Mode().IsRegular() {
				failure.Detail = fmt.Sprintf("assigned repair %s path %s is not a regular file and was not performed", id, path)
				addRepairFailure(result, failure)
				continue
			}
			realRoot, err := filepath.EvalSymlinks(repoRoot)
			if err != nil {
				return fmt.Errorf("resolve assigned repair repository root %q: %w", repoRoot, err)
			}
			realPath, err := filepath.EvalSymlinks(resolved)
			if err != nil {
				return fmt.Errorf("resolve assigned repair path %q: %w", resolved, err)
			}
			if filepath.Clean(realPath) != filepath.Join(filepath.Clean(realRoot), filepath.FromSlash(path)) {
				failure.Detail = fmt.Sprintf("assigned repair %s path %s resolves through a symlink and was not performed", id, path)
				addRepairFailure(result, failure)
				continue
			}
			content, err := os.ReadFile(resolved)
			if err != nil {
				return fmt.Errorf("read assigned repair path %q: %w", resolved, err)
			}
			state = preparedRepairPath{resolved: resolved, content: content, mode: info.Mode().Perm()}
		}

		before := []byte(repair.Before)
		after := []byte(repair.After)
		switch occurrences := bytes.Count(state.content, before); occurrences {
		case 0:
			if bytes.Contains(state.content, after) {
				prepared[path] = state
				continue
			}
			failure.Detail = fmt.Sprintf("assigned repair %s was not performed: %s contains neither its before nor after text", id, path)
			addRepairFailure(result, failure)
		case 1:
			state.content = bytes.Replace(state.content, before, after, 1)
			prepared[path] = state
			applied = append(applied, PerformedRepair{ID: id, Path: path})
		default:
			failure.Detail = fmt.Sprintf("assigned repair %s matches %d places in %s and was not performed", id, occurrences, path)
			addRepairFailure(result, failure)
		}
	}
	if len(result.RepairFailures) > 0 {
		return nil
	}

	written := make(map[string]bool, len(applied))
	for _, repair := range applied {
		if written[repair.Path] {
			continue
		}
		written[repair.Path] = true
		state := prepared[repair.Path]
		if err := os.WriteFile(state.resolved, state.content, state.mode); err != nil {
			return fmt.Errorf("write assigned repair path %q: %w", state.resolved, err)
		}
		verified, err := os.ReadFile(state.resolved)
		if err != nil {
			return fmt.Errorf("verify assigned repair path %q: %w", state.resolved, err)
		}
		if !bytes.Equal(verified, state.content) {
			addRepairFailure(result, RepairFailure{
				ID: repair.ID, Path: repair.Path,
				Detail: fmt.Sprintf("assigned repair %s write to %s could not be verified", repair.ID, repair.Path),
			})
			return nil
		}
	}
	result.Performed = append(result.Performed, applied...)
	return nil
}

func addRepairFailure(result *MechanicalResult, failure RepairFailure) {
	result.RepairFailures = append(result.RepairFailures, failure)
}

// ProspectiveTaskCommit names the exact parent and paths of an uncreated Task commit.
type ProspectiveTaskCommit struct {
	TaskID   string
	TaskFile string
	Parent   string
	Changed  []string
}

func mechanicalTaskCommitSubject(commit MechanicalTaskCommit) string {
	if commit.SHA == "" {
		return commit.TaskID + "'s prospective commit"
	}
	return commit.TaskID + " commit " + commit.SHA
}

// AuditProspectiveTaskCommit applies the gate's per-commit authorization audit.
func AuditProspectiveTaskCommit(ctx context.Context, request MechanicalRequest, commit ProspectiveTaskCommit) ([]MechanicalFinding, error) {
	result := MechanicalResult{}
	err := auditMechanicalTaskCommit(ctx, &result, request.RepoRoot, request,
		MechanicalTaskCommit{TaskID: commit.TaskID, TaskFile: commit.TaskFile}, commit.Parent, commit.Changed, true)
	return result.Findings, err
}

func detectMechanicalAuthPaths(ctx context.Context, result *MechanicalResult, repoRoot string, request MechanicalRequest) error {
	if request.TaskCommitsFromRunStart {
		addMechanicalSkip(result, DetectorMechanicalAuthPaths, MechanicalSkipEarlierRunTaskCommits)
	}
	if !mechanicalAuthorizationReferencePresent(request.AuthorizationReference) && cleanMechanicalPath(request.AuthorizationPath) == "" {
		addMechanicalSkip(result, DetectorMechanicalAuthPaths, "tooling authorization")
		return nil
	}
	if len(request.TaskCommits) == 0 {
		addMechanicalSkip(result, DetectorMechanicalAuthPaths, "Task commits")
		return nil
	}
	projectRepoRoot := repoRoot
	if mechanicalAuthorizationReferencePresent(request.AuthorizationReference) && strings.TrimSpace(request.AuthorizationReference.Location.ProjectRepoRoot) != "" {
		projectRepoRoot = request.AuthorizationReference.Location.ProjectRepoRoot
	}
	for _, commit := range request.TaskCommits {
		var changed []string
		exists, err := mechanicalCommitExists(ctx, projectRepoRoot, commit.SHA)
		if err != nil {
			return err
		}
		if exists {
			changed, err = mechanicalChangedPaths(ctx, projectRepoRoot, commit.SHA)
			if err != nil {
				return err
			}
		}
		if err := auditMechanicalTaskCommit(ctx, result, repoRoot, request, commit, commit.SHA+"^1", changed, false); err != nil {
			return err
		}
	}
	return nil
}

func auditMechanicalTaskCommit(ctx context.Context, result *MechanicalResult, repoRoot string, request MechanicalRequest, taskCommit MechanicalTaskCommit, parent string, changed []string, prospective bool) error {
	missing := request.AuthorizationPath
	authorizationPath := cleanMechanicalPath(request.AuthorizationPath)
	authorizationRepoRoot := repoRoot
	authorizationRevision := ""
	projectRepoRoot := repoRoot
	deliveryTarget := request.DeliveryTargetRevision
	sameRepository := true
	resolvedReference := mechanicalAuthorizationReferencePresent(request.AuthorizationReference)
	if resolvedReference {
		reference := request.AuthorizationReference
		if strings.TrimSpace(reference.Path) != "" {
			missing = reference.Path
		}
		authorizationPath = cleanMechanicalPath(reference.Location.SpecRelativePath)
		authorizationRepoRoot = filepath.Clean(reference.Location.SpecRepoRoot)
		authorizationRevision = strings.TrimSpace(reference.Location.SpecRevision)
		projectRepoRoot = filepath.Clean(reference.Location.ProjectRepoRoot)
		deliveryTarget = strings.TrimSpace(reference.Location.DeliveryTarget)
		if authorizationPath == "" || strings.TrimSpace(reference.Location.SpecRepoRoot) == "" ||
			strings.TrimSpace(reference.Location.ProjectRepoRoot) == "" || authorizationRevision == "" {
			addMechanicalFinding(result, MechanicalFinding{
				Code: CodeMechanicalAuthPaths, File: missing, Line: 1,
				Detail: "resolved authorization reference does not name a complete Spec and project repository location",
				Fix:    "Carry the constraint reader's resolved authorization reference into the mechanical request.",
			})
			return nil
		}
		var err error
		sameRepository, err = mechanicalRepositoriesShareHistory(ctx, authorizationRepoRoot, projectRepoRoot)
		if err != nil {
			return err
		}
	}
	if strings.TrimSpace(missing) == "" {
		missing = "tooling authorization"
	}
	if !resolvedReference {
		authorizationRevision = strings.TrimSpace(deliveryTarget)
	}
	if !resolvedReference && authorizationPath == "" {
		if !prospective {
			addMechanicalSkip(result, DetectorMechanicalAuthPaths, missing)
		}
		return nil
	}
	if !prospective && len(request.TaskCommits) == 0 {
		addMechanicalSkip(result, DetectorMechanicalAuthPaths, "Task commits")
		return nil
	}

	targetRevision, targetAvailable, err := mechanicalResolveCommit(ctx, projectRepoRoot, deliveryTarget)
	if err != nil {
		return err
	}

	if strings.TrimSpace(taskCommit.SHA) == "" && !prospective {
		addMechanicalSkip(result, DetectorMechanicalAuthPaths, "Task commit for "+taskCommit.TaskID)
		return nil
	}
	if !prospective {
		exists, err := mechanicalCommitExists(ctx, projectRepoRoot, taskCommit.SHA)
		if err != nil {
			return err
		}
		if !exists {
			read := unresolvedMechanicalAuthorizationRead(
				taskCommit.TaskID,
				taskCommit.SHA,
				authorizationPath,
				authorizationRevision,
				spec.AuthorizationReasonUnavailableRevision,
				"task_commit",
				taskCommit.SHA,
				fmt.Sprintf("Task commit %q is unavailable", taskCommit.SHA),
			)
			result.AuthorizationReads = append(result.AuthorizationReads, read)
			addMechanicalAuthorizationReadFinding(result, taskCommit, read)
			return nil
		}
	}
	if !targetAvailable {
		detail := "delivery target revision is required"
		if strings.TrimSpace(deliveryTarget) != "" {
			detail = fmt.Sprintf("delivery target revision %q is unavailable", deliveryTarget)
		}
		read := unresolvedMechanicalAuthorizationRead(
			taskCommit.TaskID,
			taskCommit.SHA,
			authorizationPath,
			authorizationRevision,
			spec.AuthorizationReasonUnavailableRevision,
			"delivery_target_revision",
			deliveryTarget,
			detail,
		)
		result.AuthorizationReads = append(result.AuthorizationReads, read)
		addMechanicalAuthorizationReadFinding(result, taskCommit, read)
		return nil
	}

	authorizingRevision, available, err := mechanicalAuthorizingParentRevision(ctx, projectRepoRoot, targetRevision, parent)
	if err != nil {
		return err
	}
	if !available {
		read := unresolvedMechanicalAuthorizationRead(
			taskCommit.TaskID,
			taskCommit.SHA,
			authorizationPath,
			targetRevision,
			spec.AuthorizationReasonUnavailableRevision,
			"authorizing_revision",
			targetRevision,
			fmt.Sprintf("Task commit %s has no authorizing ancestor in delivery target %s", taskCommit.SHA, targetRevision),
		)
		result.AuthorizationReads = append(result.AuthorizationReads, read)
		addMechanicalAuthorizationReadFinding(result, taskCommit, read)
		return nil
	}

	readRevision := authorizingRevision
	if !sameRepository {
		readRevision = authorizationRevision
	}
	read, authorization := readMechanicalAuthorization(ctx, authorizationRepoRoot, authorizationPath, request.ConsumingSpec, readRevision, taskCommit.TaskID, taskCommit.SHA)
	projectAuthorizationPath := authorizationPath
	projectReadPath := cleanMechanicalPath(read.Source.Path)
	if !sameRepository {
		projectAuthorizationPath = ""
		projectReadPath = ""
	}
	changedAuthorizationPath := mechanicalChangedAuthorizationPath(changed, projectAuthorizationPath, projectReadPath)
	if changedAuthorizationPath != "" {
		addMechanicalSelfApprovalFinding(result, taskCommit, read.Source.Path, changedAuthorizationPath)
	}
	if changedAuthorizationPath == "" && sameRepository {
		covered, err := mechanicalAuthorizationCoversChangedPaths(
			projectRepoRoot,
			read,
			authorization,
			changed,
			cleanMechanicalPath(taskCommit.TaskFile),
			projectAuthorizationPath,
			projectReadPath,
		)
		if err != nil {
			return err
		}
		if !covered {
			parentRecordPath := projectReadPath
			if parentRecordPath == "" {
				parentRecordPath = projectAuthorizationPath
			}
			grantRevision, matches, err := mechanicalGrantRanUnderRevision(
				ctx,
				projectRepoRoot,
				targetRevision,
				parent,
				parentRecordPath,
			)
			if err != nil {
				return err
			}
			if matches {
				read, authorization = readMechanicalAuthorization(
					ctx,
					authorizationRepoRoot,
					parentRecordPath,
					request.ConsumingSpec,
					grantRevision,
					taskCommit.TaskID,
					taskCommit.SHA,
				)
				projectReadPath = cleanMechanicalPath(read.Source.Path)
			}
		}
	}
	result.AuthorizationReads = append(result.AuthorizationReads, read)
	if read.Outcome != spec.AuthorizationGranted {
		if changedAuthorizationPath == "" {
			addMechanicalAuthorizationReadFinding(result, taskCommit, read)
		}
		return nil
	}
	bounded := make(map[string]bool, len(authorization.Record.Paths))
	for _, declared := range authorization.Record.Paths {
		if clean := cleanMechanicalPath(declared); clean != "" {
			bounded[clean] = true
		}
	}
	regenerated, err := mechanicalRegenerationOutputs(projectRepoRoot, authorization.Record.Regenerations)
	if err != nil {
		return fmt.Errorf("resolve sanctioned regeneration outputs from %q: %w", read.Source.Path, err)
	}
	taskFile := cleanMechanicalPath(taskCommit.TaskFile)
	for _, changedPath := range changed {
		if changedPath == taskFile {
			continue
		}
		if changedPath == projectAuthorizationPath || changedPath == projectReadPath {
			continue
		}
		if !GovernedPath(changedPath) || bounded[changedPath] || regenerated[changedPath] {
			continue
		}
		addMechanicalFinding(result, MechanicalFinding{
			Code: CodeMechanicalAuthPaths, File: read.Source.Path, Line: 1,
			Detail: fmt.Sprintf(
				"Task %s changes %s outside authorization grant %s's exact bounded files",
				mechanicalTaskCommitSubject(taskCommit), changedPath, read.Source.Path,
			),
			Fix:     "Move the path into an expressly authorized Task or narrow the commit to the written authorization and assigned Task file.",
			RowHint: taskCommit.TaskID,
		})
	}
	return nil
}

func mechanicalAuthorizationCoversChangedPaths(
	repoRoot string,
	read MechanicalAuthorizationRead,
	authorization spec.AuthorizationResolution,
	changed []string,
	taskFile string,
	authorizationPath string,
	readPath string,
) (bool, error) {
	if read.Outcome != spec.AuthorizationGranted {
		return false, nil
	}
	bounded := make(map[string]bool, len(authorization.Record.Paths))
	for _, declared := range authorization.Record.Paths {
		if clean := cleanMechanicalPath(declared); clean != "" {
			bounded[clean] = true
		}
	}
	if len(bounded) == 0 {
		return false, nil
	}
	regenerated, err := mechanicalRegenerationOutputs(repoRoot, authorization.Record.Regenerations)
	if err != nil {
		return false, fmt.Errorf("resolve sanctioned regeneration outputs from %q: %w", read.Source.Path, err)
	}
	for _, changedPath := range changed {
		if changedPath == taskFile || changedPath == authorizationPath || changedPath == readPath {
			continue
		}
		if GovernedPath(changedPath) && !bounded[changedPath] && !regenerated[changedPath] {
			return false, nil
		}
	}
	return true, nil
}

func mechanicalAuthorizationReferencePresent(reference MechanicalAuthorizationReference) bool {
	location := reference.Location
	return strings.TrimSpace(location.SpecRepoRoot) != "" ||
		strings.TrimSpace(location.SpecRevision) != "" ||
		strings.TrimSpace(location.SpecRelativePath) != "" ||
		strings.TrimSpace(location.ProjectRepoRoot) != "" ||
		strings.TrimSpace(location.DeliveryTarget) != ""
}

func mechanicalChangedAuthorizationPath(changed []string, requestedPath, readPath string) string {
	for _, changedPath := range changed {
		if changedPath == requestedPath || changedPath == readPath {
			return changedPath
		}
	}
	return ""
}

func addMechanicalSelfApprovalFinding(result *MechanicalResult, taskCommit MechanicalTaskCommit, recordPath, changedPath string) {
	if recordPath == "" {
		recordPath = changedPath
	}
	addMechanicalFinding(result, MechanicalFinding{
		Code: CodeMechanicalAuthPaths, File: recordPath, Line: 1,
		Detail: fmt.Sprintf(
			"Task %s changes authorization grant %s in the commit that consumes it",
			mechanicalTaskCommitSubject(taskCommit), changedPath,
		),
		Fix:     "Land the authorization record in the delivery target ancestry before the Task commit that consumes it.",
		RowHint: taskCommit.TaskID,
	})
}

func mechanicalAuthorizingParentRevision(ctx context.Context, repoRoot, deliveryTarget, parent string) (string, bool, error) {
	parent, available, err := mechanicalResolveCommit(ctx, repoRoot, parent)
	if err != nil || !available {
		return "", available, err
	}
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "-c", "core.fsmonitor=false", "merge-base", deliveryTarget, parent)
	command.Env = mechanicalGitEnvironment()
	output, err := command.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return "", false, nil
		}
		return "", false, fmt.Errorf("resolve authorizing ancestor for %q against delivery target %q: %w: %s", parent, deliveryTarget, err, strings.TrimSpace(string(output)))
	}
	ancestor := strings.TrimSpace(string(output))
	if ancestor == "" || strings.Contains(ancestor, "\n") {
		return "", false, fmt.Errorf("resolve authorizing ancestor for %q: Git returned invalid revision %q", parent, ancestor)
	}
	return ancestor, true, nil
}

func mechanicalGrantRanUnderRevision(
	ctx context.Context,
	repoRoot string,
	deliveryTarget string,
	parent string,
	recordPath string,
) (string, bool, error) {
	if recordPath == "" {
		return "", false, nil
	}
	parentBlob, present, err := mechanicalBlobAtPath(ctx, repoRoot, parent, recordPath)
	if err != nil || !present {
		return "", false, err
	}
	targetBlob, present, err := mechanicalBlobAtPath(ctx, repoRoot, deliveryTarget, recordPath)
	if err != nil || !present || targetBlob != parentBlob {
		return "", false, err
	}

	command := exec.CommandContext(
		ctx,
		"git", "-C", repoRoot, "-c", "core.fsmonitor=false",
		"log", "-1", "--format=%H", deliveryTarget, "--", recordPath,
	)
	command.Env = mechanicalGitEnvironment()
	output, err := command.CombinedOutput()
	if err != nil {
		return "", false, fmt.Errorf("find delivery-target authorization revision for %q at %q: %w: %s", recordPath, deliveryTarget, err, strings.TrimSpace(string(output)))
	}
	revision := strings.TrimSpace(string(output))
	if revision == "" {
		return "", false, nil
	}
	if strings.Contains(revision, "\n") {
		return "", false, fmt.Errorf("find delivery-target authorization revision for %q: Git returned invalid revision %q", recordPath, revision)
	}
	revisionBlob, present, err := mechanicalBlobAtPath(ctx, repoRoot, revision, recordPath)
	if err != nil || !present || revisionBlob != parentBlob {
		return "", false, err
	}
	return revision, true, nil
}

func mechanicalBlobAtPath(ctx context.Context, repoRoot, revision, path string) (string, bool, error) {
	command := exec.CommandContext(
		ctx,
		"git", "-C", repoRoot, "-c", "core.fsmonitor=false",
		"ls-tree", "-z", "--full-tree", revision, "--", path,
	)
	command.Env = mechanicalGitEnvironment()
	output, err := command.CombinedOutput()
	if err != nil {
		return "", false, fmt.Errorf("read Git object for %q at %q: %w: %s", path, revision, err, strings.TrimSpace(string(output)))
	}
	entry := strings.TrimSuffix(string(output), "\x00")
	if entry == "" {
		return "", false, nil
	}
	if strings.Contains(entry, "\x00") {
		return "", false, fmt.Errorf("read Git object for %q at %q: Git returned multiple entries", path, revision)
	}
	metadata, foundPath, ok := strings.Cut(entry, "\t")
	fields := strings.Fields(metadata)
	if !ok || foundPath != path || len(fields) != 3 || fields[1] != "blob" || fields[2] == "" {
		return "", false, fmt.Errorf("read Git object for %q at %q: Git returned invalid entry %q", path, revision, entry)
	}
	return fields[2], true, nil
}

func mechanicalRepositoryRoot(ctx context.Context, workDir string) (string, error) {
	command := exec.CommandContext(ctx, "git", "-C", workDir, "-c", "core.fsmonitor=false", "rev-parse", "--show-toplevel")
	command.Env = mechanicalGitEnvironment()
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("resolve Git repository root from %q: %w: %s", workDir, err, strings.TrimSpace(string(output)))
	}
	root := strings.TrimSpace(string(output))
	if root == "" || strings.Contains(root, "\n") {
		return "", fmt.Errorf("resolve Git repository root from %q: Git returned invalid root %q", workDir, root)
	}
	return filepath.Clean(root), nil
}

func mechanicalRepositoriesShareHistory(ctx context.Context, first, second string) (bool, error) {
	firstCommonDir, err := mechanicalRepositoryCommonDir(ctx, first)
	if err != nil {
		return false, err
	}
	secondCommonDir, err := mechanicalRepositoryCommonDir(ctx, second)
	if err != nil {
		return false, err
	}
	return firstCommonDir == secondCommonDir, nil
}

func mechanicalRepositoryCommonDir(ctx context.Context, repoRoot string) (string, error) {
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "-c", "core.fsmonitor=false", "rev-parse", "--path-format=absolute", "--git-common-dir")
	command.Env = mechanicalGitEnvironment()
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("resolve Git common directory from %q: %w: %s", repoRoot, err, strings.TrimSpace(string(output)))
	}
	commonDir := strings.TrimSpace(string(output))
	if commonDir == "" || strings.Contains(commonDir, "\n") {
		return "", fmt.Errorf("resolve Git common directory from %q: Git returned invalid path %q", repoRoot, commonDir)
	}
	if resolved, err := filepath.EvalSymlinks(commonDir); err == nil {
		return filepath.Clean(resolved), nil
	}
	absolute, err := filepath.Abs(commonDir)
	if err != nil {
		return "", fmt.Errorf("resolve Git common directory %q: %w", commonDir, err)
	}
	return filepath.Clean(absolute), nil
}

func mechanicalResolveCommit(ctx context.Context, repoRoot, revision string) (string, bool, error) {
	revision = strings.TrimSpace(revision)
	if revision == "" || strings.ContainsAny(revision, "\x00\r\n") {
		return "", false, nil
	}
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "-c", "core.fsmonitor=false", "rev-parse", "--verify", "--end-of-options", revision+"^{commit}")
	command.Env = mechanicalGitEnvironment()
	output, err := command.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("resolve Git revision %q: %w: %s", revision, err, strings.TrimSpace(string(output)))
	}
	resolved := strings.TrimSpace(string(output))
	if resolved == "" || strings.Contains(resolved, "\n") {
		return "", false, fmt.Errorf("resolve Git revision %q: Git returned invalid revision %q", revision, resolved)
	}
	return resolved, true, nil
}

func readMechanicalAuthorization(
	ctx context.Context,
	repoRoot string,
	requestedPath string,
	consumingSpec string,
	revision string,
	taskID string,
	commit string,
) (MechanicalAuthorizationRead, spec.AuthorizationResolution) {
	recordPath := requestedPath
	if discovered := discoverMechanicalAuthorizationPaths(ctx, repoRoot, revision, requestedPath); len(discovered) > 0 {
		recordPath = discovered[0]
	}
	resolution := spec.ReadAuthorization(ctx, spec.AuthorizationReadRequest{
		RepoRoot:   repoRoot,
		RecordPath: recordPath,
		Revision:   revision,
		Role:       authorizationRole(recordPath),
		AskingSpec: consumingSpec,
	})
	if mechanicalLegacyAuthorizationGrants(resolution) {
		resolution.Outcome = spec.AuthorizationGranted
		resolution.Reason = spec.AuthorizationReason{}
	}
	return MechanicalAuthorizationRead{
		TaskID:  taskID,
		Commit:  commit,
		Outcome: resolution.Outcome,
		Source:  resolution.Record.Source,
		Reason:  resolution.Reason,
	}, resolution
}

func mechanicalLegacyAuthorizationGrants(resolution spec.AuthorizationResolution) bool {
	record := resolution.Record
	return record.Role == spec.AuthorizationRoleLegacy &&
		resolution.Outcome == spec.AuthorizationRefused &&
		resolution.Reason.Code == spec.AuthorizationReasonConsuming &&
		len(record.Consuming) == 0 &&
		record.Status == spec.AuthorizationStatusApproved &&
		!record.GrantedAt.IsZero() &&
		strings.TrimSpace(record.Action) != "" &&
		len(record.Paths) > 0
}

func discoverMechanicalAuthorizationPaths(ctx context.Context, repoRoot, revision, requestedPath string) []string {
	command := exec.CommandContext(
		ctx,
		"git", "-C", repoRoot, "-c", "core.fsmonitor=false",
		"ls-tree", "-r", "--name-only", revision, "--",
		"docs/specs", "docs/history/specs", "docs/workflow/authorizations",
	)
	command.Env = mechanicalGitEnvironment()
	output, err := command.Output()
	if err != nil {
		return nil
	}
	present := make(map[string]bool)
	for _, candidate := range strings.Split(string(output), "\n") {
		candidate = cleanMechanicalPath(candidate)
		if candidate != "" {
			present[candidate] = true
		}
	}
	candidates := []string{requestedPath}
	if slug, archived, ok := mechanicalSpecAuthorizationIdentity(requestedPath); ok {
		counterpart := "docs/history/specs/" + slug + "/_authorization.md"
		if archived {
			counterpart = "docs/specs/" + slug + "/_authorization.md"
		}
		candidates = append(candidates, counterpart)
	}
	var discovered []string
	for _, candidate := range candidates {
		if present[candidate] {
			discovered = append(discovered, candidate)
		}
	}
	return discovered
}

func mechanicalSpecAuthorizationIdentity(recordPath string) (slug string, archived bool, ok bool) {
	for _, location := range []struct {
		prefix   string
		archived bool
	}{
		{prefix: "docs/specs/"},
		{prefix: "docs/history/specs/", archived: true},
	} {
		if !strings.HasPrefix(recordPath, location.prefix) || !strings.HasSuffix(recordPath, "/_authorization.md") {
			continue
		}
		slug = strings.TrimSuffix(strings.TrimPrefix(recordPath, location.prefix), "/_authorization.md")
		if slug != "" && !strings.Contains(slug, "/") {
			return slug, location.archived, true
		}
	}
	return "", false, false
}

func unresolvedMechanicalAuthorizationRead(
	taskID string,
	commit string,
	recordPath string,
	revision string,
	code spec.AuthorizationReasonCode,
	field string,
	value string,
	detail string,
) MechanicalAuthorizationRead {
	return MechanicalAuthorizationRead{
		TaskID:  taskID,
		Commit:  commit,
		Outcome: spec.AuthorizationUnresolved,
		Source:  spec.AuthorizationSource{Path: recordPath, Revision: revision},
		Reason:  spec.AuthorizationReason{Code: code, Field: field, Value: value, Detail: detail},
	}
}

func addMechanicalAuthorizationReadFinding(result *MechanicalResult, taskCommit MechanicalTaskCommit, read MechanicalAuthorizationRead) {
	detail := strings.TrimSpace(read.Reason.Detail)
	if detail == "" {
		detail = "authorization record is not an operative grant"
	}
	addMechanicalFinding(result, MechanicalFinding{
		Code: CodeMechanicalAuthPaths, File: read.Source.Path, Line: 1,
		Detail: fmt.Sprintf(
			"Task %s authorization audit is %s for %s at %s: %s",
			mechanicalTaskCommitSubject(taskCommit),
			read.Outcome,
			read.Source.Path,
			read.Source.Revision,
			detail,
		),
		Fix:     "Land an operative bounded authorization in the delivery target ancestry before the consuming commit.",
		RowHint: taskCommit.TaskID,
	})
}

func parseMechanicalAuthorizationPaths(content []byte) map[string]bool {
	paths := make(map[string]bool)
	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	if strings.HasPrefix(text, "---\n") {
		if body, _, found := strings.Cut(text[len("---\n"):], "\n---"); found {
			var frontmatter struct {
				Paths []string `yaml:"paths"`
			}
			if yaml.Unmarshal([]byte(body), &frontmatter) == nil {
				for _, declared := range frontmatter.Paths {
					if clean := cleanMechanicalPath(declared); clean != "" {
						paths[clean] = true
					}
				}
			}
		}
	}

	inBoundedFiles := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			inBoundedFiles = strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(trimmed, "## ")), "Bounded files")
			continue
		}
		if !inBoundedFiles {
			continue
		}
		for _, match := range backtickPattern.FindAllStringSubmatch(line, -1) {
			if clean := cleanMechanicalPath(match[1]); clean != "" {
				paths[clean] = true
			}
		}
	}
	return paths
}

func mechanicalRegenerationOutputs(repoRoot string, declarations []spec.AuthorizationRegeneration) (map[string]bool, error) {
	outputs := make(map[string]bool)
	for _, declaration := range declarations {
		if declaration.Outputs != nil {
			valid := true
			seen := make(map[string]bool, len(declaration.Outputs))
			for _, output := range declaration.Outputs {
				clean := cleanMechanicalPath(output)
				if clean == "" || clean != output || strings.ContainsAny(clean, "*?") || seen[clean] {
					valid = false
					break
				}
				seen[clean] = true
			}
			if !valid || len(seen) == 0 {
				continue
			}
			for output := range seen {
				outputs[output] = true
			}
			continue
		}
		resolved, err := baseline.OutputsFor(repoRoot, declaration.Command)
		if err != nil {
			return nil, fmt.Errorf("resolve outputs for command %q: %w", declaration.Command, err)
		}
		for _, output := range resolved {
			outputs[output] = true
		}
	}
	return outputs, nil
}

func mechanicalGitEnvironment() []string {
	environment := make([]string, 0, len(os.Environ())+1)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "GIT_OPTIONAL_LOCKS=") {
			continue
		}
		environment = append(environment, entry)
	}
	return append(environment, "GIT_OPTIONAL_LOCKS=0")
}

func cleanMechanicalPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || filepath.IsAbs(value) || strings.Contains(value, `\`) {
		return ""
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(value)))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return ""
	}
	return clean
}

func detectMechanicalConsequentOrder(ctx context.Context, result *MechanicalResult, repoRoot string, declarations []ConsequentFixDeclaration) error {
	if len(declarations) == 0 {
		addMechanicalSkip(result, DetectorMechanicalConsequentOrder, "consequent-fix declaration")
		return nil
	}
	for _, declaration := range declarations {
		file := declaration.File
		if file == "" {
			file = "Task Graph"
		}
		line := declaration.Line
		if line < 1 {
			line = 1
		}
		if declaration.CauseCommit == "" || declaration.FixCommit == "" {
			addMechanicalSkip(result, DetectorMechanicalConsequentOrder, "consequent-fix commit reference in "+file)
			continue
		}
		if declaration.CauseCommit == declaration.FixCommit {
			addMechanicalFinding(result, MechanicalFinding{
				Code: CodeMechanicalConsequentOrder, File: file, Line: line,
				Detail:  "consequent fix is folded into the commit that caused it: " + declaration.CauseCommit,
				Fix:     "Land the consequent fix in its own commit after the authorized cause commit.",
				RowHint: declaration.RowHint,
			})
			continue
		}
		missingCommit := ""
		for _, sha := range []string{declaration.CauseCommit, declaration.FixCommit} {
			exists, err := mechanicalCommitExists(ctx, repoRoot, sha)
			if err != nil {
				return err
			}
			if !exists {
				missingCommit = sha
				break
			}
		}
		if missingCommit != "" {
			addMechanicalSkip(result, DetectorMechanicalConsequentOrder, "Git commit "+missingCommit)
			continue
		}
		ordered, err := mechanicalIsAncestor(ctx, repoRoot, declaration.CauseCommit, declaration.FixCommit)
		if err != nil {
			return err
		}
		if !ordered {
			addMechanicalFinding(result, MechanicalFinding{
				Code: CodeMechanicalConsequentOrder, File: file, Line: line,
				Detail:  fmt.Sprintf("consequent fix commit %s is not ordered after cause commit %s", declaration.FixCommit, declaration.CauseCommit),
				Fix:     "Order the consequent fix after the commit that caused it, preserving chronological ancestry.",
				RowHint: declaration.RowHint,
			})
		}
	}
	return nil
}

// qaReportNameGlob matches the QA Report family a gate writes into a Spec's qa
// directory: qa-report-YYYY-MM-DD.md and its same-date -NN reruns.
const qaReportNameGlob = "qa-report-*.md"

// newestMechanicalReportPath names the one QA Report the stage validates: the
// newest member of the qa-report-*.md family in the directory the caller named,
// whichever member of it the caller asked for. Every older report is read by
// nothing, so a refusal one run wrote cannot block the run that supersedes it.
// The caller's path names the QA directory; the directory names its own
// authority.
//
// Recency is spec.NewestQAReportFromPaths — the same date-then-run-sequence key
// spec.NewestQAReport applies to the filesystem and the worktree reconciler
// applies to a Git tree. Raw filename order is not that key: "." sorts above
// "-", so it reads a date's first report as newer than every same-date rerun
// that supersedes it. A stage that sorted by name would disagree with the
// callers that hand it a path about which report is current, which is how a
// superseded one gets read again.
//
// A caller that names a report outside the family — a fixture, a draft under
// another name — is answered with its own path. There is no family for it to be
// the newest of, and redirecting that read would discard the report the caller
// meant. For the same reason a carried row's establishing report is loaded by
// its exact cited path and never through here: that citation names one report
// on purpose, and pointing it at the newest would move the evidence a carried
// row rests on.
func newestMechanicalReportPath(repoRoot, requested string) (string, error) {
	clean := cleanMechanicalPath(requested)
	if clean == "" || !isQAReportName(filepath.Base(filepath.FromSlash(clean))) {
		return requested, nil
	}
	directory := filepath.ToSlash(filepath.Dir(filepath.FromSlash(clean)))
	resolved, ok := resolveRepositoryPath(repoRoot, directory)
	if !ok {
		return requested, nil
	}
	pattern := filepath.Join(resolved, qaReportNameGlob)
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return "", fmt.Errorf("list QA Reports matching %q: %w", pattern, err)
	}
	reports := make([]string, 0, len(matches))
	for _, match := range matches {
		candidate := cleanMechanicalPath(filepath.ToSlash(filepath.Join(directory, filepath.Base(match))))
		if candidate != "" {
			reports = append(reports, candidate)
		}
	}
	// A directory with no report on disk answers with the requested path, so a
	// caller that names one that is gone still gets the missing-report skip under
	// the name it asked for rather than an empty one.
	newest, err := spec.NewestQAReportFromPaths(reports)
	if err != nil {
		return clean, nil
	}
	return newest, nil
}

// isQAReportName reports whether one file name belongs to the QA Report family.
func isQAReportName(name string) bool {
	matched, err := filepath.Match(qaReportNameGlob, name)
	return err == nil && matched
}

func loadMechanicalReport(repoRoot, reportPath string) (mechanicalReport, bool, error) {
	resolved, ok := resolveRepositoryPath(repoRoot, reportPath)
	if !ok {
		return mechanicalReport{}, false, nil
	}
	content, err := os.ReadFile(resolved)
	if errors.Is(err, os.ErrNotExist) {
		return mechanicalReport{}, false, nil
	}
	if err != nil {
		return mechanicalReport{}, false, fmt.Errorf("read mechanical QA Report %q: %w", resolved, err)
	}
	report := parseMechanicalReport(reportPath, content)
	if _, err := spec.ReadQAReportFile(resolved); err != nil {
		report.parseError = err
	}
	return report, true, nil
}

func parseMechanicalReport(path string, content []byte) mechanicalReport {
	report := mechanicalReport{
		content:           append([]byte(nil), content...),
		path:              path,
		countLines:        make(map[string]int),
		evidenceSnapshots: make(map[string]mechanicalEvidenceRecord),
	}
	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		report.parseError = errors.New("missing YAML frontmatter")
	} else if body, _, found := strings.Cut(text[len("---\n"):], "\n---"); !found {
		report.parseError = errors.New("unterminated YAML frontmatter")
	} else {
		var document yaml.Node
		if err := yaml.Unmarshal([]byte(body), &document); err != nil {
			report.parseError = fmt.Errorf("parse YAML frontmatter: %w", err)
		} else {
			report.evidenceSnapshots, report.evidenceSnapshotsErr = mechanicalEvidenceSnapshots(document)
			counts, lines, err := mechanicalBlockedCounts(document)
			if err != nil {
				report.parseError = err
			} else {
				report.rowsBlockedEnvironment = counts["rows_blocked_environment"]
				report.rowsBlockedFinding = counts["rows_blocked_finding"]
				report.rowsBlockedDeclared = counts["rows_blocked_declared"]
				report.rowsBlockedPrecondition = counts["rows_blocked_precondition"]
				report.countLines = lines
			}
		}
	}

	allLines := strings.Split(text, "\n")
	results := spec.ReadQAResults(path, content)
	report.resultsBreak = results.Break
	if results.Break == nil {
		for _, table := range results.StatusTables() {
			statusColumn, evidenceColumn, provenanceColumn := -1, -1, -1
			for column, cell := range table.Header {
				switch strings.ToLower(strings.TrimSpace(cell)) {
				case "status":
					statusColumn = column
				case "evidence":
					evidenceColumn = column
				case "provenance":
					provenanceColumn = column
				}
			}
			for _, data := range table.Rows {
				if statusColumn < 0 || statusColumn >= len(data.Cells) {
					continue
				}
				row := mechanicalReportRow{id: data.Cells[0], status: data.Cells[statusColumn], line: data.Line}
				if evidenceColumn >= 0 && evidenceColumn < len(data.Cells) {
					row.evidence = data.Cells[evidenceColumn]
				}
				if provenanceColumn >= 0 && provenanceColumn < len(data.Cells) {
					row.provenance = data.Cells[provenanceColumn]
				}
				report.rows = append(report.rows, row)
			}
		}
	}
	parseMechanicalRowInputs(allLines, report.rows)
	return report
}

func mechanicalEvidenceSnapshots(document yaml.Node) (map[string]mechanicalEvidenceRecord, error) {
	records := make(map[string]mechanicalEvidenceRecord)
	if len(document.Content) == 0 || document.Content[0].Kind != yaml.MappingNode {
		return records, nil
	}
	mapping := document.Content[0]
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		if mapping.Content[index].Value != "evidence_snapshots" {
			continue
		}
		var raw map[string]struct {
			Head   string `yaml:"head"`
			Inputs []struct {
				Ref    string  `yaml:"ref"`
				Count  *int    `yaml:"count"`
				SHA256 *string `yaml:"sha256"`
				Files  []struct {
					Path   string `yaml:"path"`
					SHA256 string `yaml:"sha256"`
				} `yaml:"files"`
			} `yaml:"inputs"`
		}
		if err := mapping.Content[index+1].Decode(&raw); err != nil {
			return nil, fmt.Errorf("decode evidence_snapshots: %w", err)
		}
		for rowID, snapshot := range raw {
			record := mechanicalEvidenceRecord{head: strings.TrimSpace(snapshot.Head)}
			for _, input := range snapshot.Inputs {
				files := make([]EvidenceFile, 0, len(input.Files))
				for _, file := range input.Files {
					files = append(files, EvidenceFile{Path: strings.TrimSpace(file.Path), SHA256: strings.TrimSpace(file.SHA256)})
				}
				entry := EvidenceSnapshot{Ref: strings.TrimSpace(input.Ref), Files: files}
				if input.Count != nil {
					entry.Count = *input.Count
				}
				if input.SHA256 != nil {
					entry.SHA256 = *input.SHA256
				}
				if input.Files != nil && (input.Count != nil || input.SHA256 != nil) {
					entry.Count = -1 // presence of either recorded field makes a mixed shape invalid
				}
				record.snapshots = append(record.snapshots, entry)
			}
			records[strings.TrimSpace(rowID)] = record
		}
		return records, nil
	}
	return records, nil
}

func parseMechanicalRowInputs(lines []string, rows []mechanicalReportRow) {
	rowIndexes := make(map[string]int, len(rows))
	for index := range rows {
		rowIndexes[rows[index].id] = index
	}
	currentRow := -1
	seen := make(map[int]bool)
	invalid := make(map[int]bool)
	for index := 0; index < len(lines); index++ {
		trimmed := strings.TrimSpace(lines[index])
		if match := mechanicalRowHeading.FindStringSubmatch(trimmed); len(match) == 2 {
			currentRow = -1
			if rowIndex, ok := rowIndexes[match[1]]; ok {
				currentRow = rowIndex
			}
			continue
		}
		if currentRow < 0 || trimmed != "```yaml" {
			continue
		}
		start := index + 1
		for index++; index < len(lines) && strings.TrimSpace(lines[index]) != "```"; index++ {
		}
		if index >= len(lines) {
			invalid[currentRow] = true
			break
		}
		block := strings.Join(lines[start:index], "\n")
		var declaration struct {
			Inputs *[]struct {
				Kind EvidenceInputKind `yaml:"kind"`
				Ref  string            `yaml:"ref"`
			} `yaml:"inputs"`
		}
		if err := yaml.Unmarshal([]byte(block), &declaration); err != nil {
			if strings.HasPrefix(strings.TrimSpace(block), "inputs:") {
				invalid[currentRow] = true
			}
			continue
		}
		if declaration.Inputs == nil {
			continue
		}
		if seen[currentRow] {
			invalid[currentRow] = true
			continue
		}
		seen[currentRow] = true
		inputs := make([]EvidenceInput, 0, len(*declaration.Inputs))
		for _, input := range *declaration.Inputs {
			inputs = append(inputs, EvidenceInput{Kind: input.Kind, Ref: strings.TrimSpace(input.Ref)})
		}
		rows[currentRow].inputs = inputs
	}
	for rowIndex := range invalid {
		rows[rowIndex].inputs = nil
	}
}

func resolveCarriedRows(ctx context.Context, repoRoot string, priorReport mechanicalReport, currentHead string) ([]CarriedRow, []CarryDisposition, error) {
	carried := make([]CarriedRow, 0)
	dispositions := make([]CarryDisposition, 0, len(priorReport.rows))
	for _, priorRow := range priorReport.rows {
		row, reason, err := resolveCarriedRow(ctx, repoRoot, priorReport, priorRow, currentHead)
		if err != nil {
			return nil, nil, err
		}
		dispositions = append(dispositions, CarryDisposition{ID: priorRow.id, Carried: reason == "", Reason: reason})
		if reason == "" {
			carried = append(carried, row)
		}
	}
	return carried, dispositions, nil
}

func resolveCarriedRow(ctx context.Context, repoRoot string, priorReport mechanicalReport, priorRow mechanicalReportRow, currentHead string) (CarriedRow, string, error) {
	refuse := func(reason string) (CarriedRow, string, error) { return CarriedRow{}, reason, nil }
	establishingReport, establishingRow := priorReport, priorRow
	establishedBy, requiredHead := priorReport.path, ""
	if reportPath, head, ok := carriedRowCitation(priorRow.status); ok {
		if reportPath == priorReport.path {
			return refuse(CarryReasonEstablishingReportUnavailable)
		}
		loaded, present, err := loadMechanicalReport(repoRoot, reportPath)
		if err != nil {
			return CarriedRow{}, "", err
		}
		if !present {
			return refuse(CarryReasonEstablishingReportUnavailable)
		}
		row, found := mechanicalReportRowByID(loaded.rows, priorRow.id)
		if !found {
			return refuse(CarryReasonEstablishingReportUnavailable)
		}
		establishingReport, establishingRow, establishedBy, requiredHead = loaded, row, reportPath, head
	}
	if establishingRow.status != "pass" {
		return refuse(CarryReasonNotPass)
	}
	if len(establishingRow.inputs) == 0 {
		return refuse(CarryReasonNoInputs)
	}
	if reason, observed := AlwaysObserved(priorRow.provenance, priorRow.inputs); observed {
		return refuse(reason)
	}
	if reason, observed := AlwaysObserved(establishingRow.provenance, establishingRow.inputs); observed {
		return refuse(reason)
	}
	for _, input := range establishingRow.inputs {
		if input.Kind != EvidenceRepositoryPath {
			return refuse(CarryReasonNonRepositoryInput)
		}
	}
	if !mechanicalSnapshotKeysNamePassingRows(establishingReport) {
		return refuse(CarryReasonNoEvidenceSnapshot)
	}
	record, ok := establishingReport.evidenceSnapshots[priorRow.id]
	if !ok || strings.TrimSpace(record.head) == "" || requiredHead != "" && requiredHead != record.head {
		return refuse(CarryReasonNoEvidenceSnapshot)
	}
	exists, err := mechanicalCommitExists(ctx, repoRoot, record.head)
	if err != nil {
		return CarriedRow{}, "", err
	}
	if !exists {
		return refuse(CarryReasonEstablishingHeadUnproven)
	}
	proven, err := mechanicalIsAncestor(ctx, repoRoot, record.head, currentHead)
	if err != nil {
		return CarriedRow{}, "", err
	}
	if !proven {
		proven, err = mechanicalReportRecordedAt(ctx, repoRoot, establishingReport, record.head)
		if err != nil {
			return CarriedRow{}, "", err
		}
	}
	if !proven {
		return refuse(CarryReasonEstablishingHeadUnproven)
	}
	changed, err := worktree.PriorChangedFiles(ctx, repoRoot, record.head)
	if err != nil {
		return CarriedRow{}, "", fmt.Errorf("resolve carry-forward changed paths from %q: %w", record.head, err)
	}
	currentSnapshots, resolved, err := buildEvidenceSnapshots(ctx, repoRoot, currentHead, establishingRow.inputs)
	if err != nil {
		return CarriedRow{}, "", err
	}
	// Test movement before missing current blobs so deletion still names its path.
	row := ReportRow{ID: priorRow.id, Status: establishingRow.status, EstablishedBy: establishedBy, EstablishedHead: record.head, AncestryVerified: true, Inputs: establishingRow.inputs}
	evidencePaths, pathsResolved := mechanicalEvidenceRepositoryPaths(repoRoot, establishingReport.path, establishingRow.evidence)
	row.EvidencePaths = evidencePaths
	if reason := carryRefusal(row, currentHead, changed, record.snapshots, currentSnapshots); reason != "" {
		return refuse(reason)
	}
	if !resolved || !pathsResolved {
		return refuse(CarryReasonEvidenceDiffers)
	}
	return CarriedRow{ID: priorRow.id, EstablishedBy: establishedBy, EstablishedHead: record.head, Inputs: append([]EvidenceInput(nil), establishingRow.inputs...), Provenance: establishingRow.provenance}, "", nil
}

// mechanicalReportRecordedAt proves an unintegrated audited head using the
// exact report object in a reachable, Spec-owned QA recording commit.
func mechanicalReportRecordedAt(ctx context.Context, repoRoot string, report mechanicalReport, head string) (bool, error) {
	hash := exec.CommandContext(ctx, "git", "-C", repoRoot, "hash-object", "--stdin")
	hash.Stdin = bytes.NewReader(report.content)
	blob, err := hash.Output()
	if err != nil {
		return false, fmt.Errorf("hash establishing report %q: %w", report.path, err)
	}
	candidates := exec.CommandContext(ctx, "git", "-C", repoRoot, "log", "--all", "--full-history", "-m", "--format=%H", "--no-renames", "--", report.path)
	output, err := candidates.Output()
	if err != nil {
		return false, fmt.Errorf("find recording commits for %q: %w", report.path, err)
	}
	slug := filepath.Base(filepath.Dir(filepath.Dir(filepath.FromSlash(report.path))))
	for _, commit := range strings.Fields(string(output)) {
		info := exec.CommandContext(ctx, "git", "-C", repoRoot, "show", "-s", "--format=%P%n%(trailers:key=Roundfix-Spec,valueonly)%n%(trailers:key=Roundfix-Task)", commit)
		raw, err := info.Output()
		if err != nil {
			return false, fmt.Errorf("read recording commit %q: %w", commit, err)
		}
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		if len(lines) != 2 {
			continue
		}
		parents := strings.Fields(lines[0])
		if len(parents) == 0 || parents[0] != head || strings.TrimSpace(lines[1]) != slug {
			continue
		}
		touched := exec.CommandContext(ctx, "git", "-C", repoRoot, "diff", "--quiet", "--no-renames", head, commit, "--", report.path)
		if err := touched.Run(); err == nil {
			continue
		} else {
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
				return false, fmt.Errorf("inspect recorded report change: %w", err)
			}
		}
		object := exec.CommandContext(ctx, "git", "-C", repoRoot, "ls-tree", "--format=%(objectname)", commit, "--", report.path)
		recorded, err := object.Output()
		if err != nil {
			return false, fmt.Errorf("read recorded report object: %w", err)
		}

		if bytes.Equal(bytes.TrimSpace(recorded), bytes.TrimSpace(blob)) {
			return true, nil
		}
	}
	return false, nil
}

func mechanicalEvidenceRepositoryPaths(repoRoot, reportPath, evidence string) ([]string, bool) {
	reportDirectory := filepath.Dir(filepath.Join(repoRoot, filepath.FromSlash(reportPath)))
	seen := make(map[string]bool)
	var paths []string
	for _, target := range mechanicalEvidenceTargets(evidence) {
		target = strings.TrimSpace(strings.Split(target, "#")[0])
		if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		if filepath.IsAbs(target) || strings.Contains(target, `\`) {
			return nil, false
		}
		base := reportDirectory
		switch {
		case strings.HasPrefix(target, "qa/"):
			base = filepath.Dir(reportDirectory)
		case strings.HasPrefix(target, "docs/"):
			base = repoRoot
		}
		resolved := filepath.Clean(filepath.Join(base, filepath.FromSlash(target)))
		relative, err := filepath.Rel(repoRoot, resolved)
		if err != nil {
			return nil, false
		}
		clean := cleanMechanicalPath(filepath.ToSlash(relative))
		if clean == "" || seen[clean] {
			if clean == "" {
				return nil, false
			}
			continue
		}
		seen[clean] = true
		paths = append(paths, clean)
	}
	sort.Strings(paths)
	return paths, true
}

func mechanicalSnapshotKeysNamePassingRows(report mechanicalReport) bool {
	for rowID := range report.evidenceSnapshots {
		row, found := mechanicalReportRowByID(report.rows, rowID)
		if !found || row.status != "pass" {
			return false
		}
	}
	return true
}

func carriedRowCitation(status string) (string, string, bool) {
	match := carriedRowStatusPattern.FindStringSubmatch(strings.TrimSpace(status))
	if len(match) != 3 {
		return "", "", false
	}
	reportPath := cleanMechanicalPath(match[1])
	head := strings.TrimSpace(match[2])
	if reportPath == "" || reportPath != strings.TrimSpace(match[1]) || head == "" {
		return "", "", false
	}
	return reportPath, head, true
}

func mechanicalReportRowByID(rows []mechanicalReportRow, id string) (mechanicalReportRow, bool) {
	for _, row := range rows {
		if row.id == id {
			return row, true
		}
	}
	return mechanicalReportRow{}, false
}

func mechanicalHead(ctx context.Context, repoRoot string) (string, error) {
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "rev-parse", "--verify", "HEAD^{commit}")
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("resolve mechanical-stage Git head: %w", err)
	}
	head := strings.TrimSpace(string(output))
	if head == "" {
		return "", errors.New("resolve mechanical-stage Git head: empty commit")
	}
	return head, nil
}

func buildEvidenceSnapshots(ctx context.Context, repoRoot, head string, inputs []EvidenceInput) ([]EvidenceSnapshot, bool, error) {
	paths, err := mechanicalBlobPaths(ctx, repoRoot, head)
	if err != nil {
		return nil, false, err
	}
	snapshots := make([]EvidenceSnapshot, 0, len(inputs))
	seenRefs := make(map[string]bool, len(inputs))
	ordered := make([]mechanicalSnapshotInput, 0, len(inputs))
	for _, input := range inputs {
		ref := cleanMechanicalPath(input.Ref)
		if input.Kind != EvidenceRepositoryPath || ref == "" || ref != input.Ref || seenRefs[ref] {
			return nil, false, nil
		}
		seenRefs[ref] = true
		matcher := evidencePathMatcher(ref)
		var matches []string
		for _, candidate := range paths {
			if matcher(candidate) {
				if strings.Contains(candidate, "\n") {
					return nil, false, nil
				}
				matches = append(matches, candidate)
			}
		}
		if len(matches) == 0 {
			return nil, false, nil
		}
		ordered = append(ordered, mechanicalSnapshotInput{ref: ref, matches: matches})
	}

	digests, err := mechanicalBlobDigests(ctx, repoRoot, head, ordered)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, false, ctxErr
		}
		return nil, false, err
	}
	for _, input := range ordered {
		files := make([]EvidenceFile, 0, len(input.matches))
		for _, path := range input.matches {
			digest := digests[path]
			if digest == "" {
				return nil, false, fmt.Errorf("read blob at Git head %q for path %q: no content", head, path)
			}
			files = append(files, EvidenceFile{Path: path, SHA256: digest})
		}
		snapshots = append(snapshots, EvidenceSnapshot{Ref: input.ref, Files: files})
	}
	return snapshots, true, nil
}

// mechanicalSnapshotInput groups one evidence ref with the tracked paths it
// matched, so blob contents can be read in one batched process per head.
type mechanicalSnapshotInput struct {
	ref     string
	matches []string
}

// mechanicalBlobDigests reads the blob content for every matched path in one
// git cat-file --batch process, writing each object spec to stdin and parsing
// the length-prefixed records from stdout in match order. It returns a SHA256
// digest per repository-relative path.
func mechanicalBlobDigests(ctx context.Context, repoRoot, head string, inputs []mechanicalSnapshotInput) (map[string]string, error) {
	ordered := make([]string, 0)
	saw := make(map[string]bool)
	for _, input := range inputs {
		for _, path := range input.matches {
			if !saw[path] {
				saw[path] = true
				ordered = append(ordered, path)
			}
		}
	}

	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "cat-file", "--batch")
	stdin, err := command.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open cat-file stdin: %w", err)
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open cat-file stdout: %w", err)
	}
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("start git cat-file --batch: %w", err)
	}
	writeErr := make(chan error, 1)
	go func() {
		writer := bufio.NewWriter(stdin)
		for _, path := range ordered {
			if _, err := writer.WriteString(head + ":" + path + "\n"); err != nil {
				writeErr <- err
				return
			}
		}
		if err := writer.Flush(); err != nil {
			writeErr <- err
			return
		}
		if err := stdin.Close(); err != nil {
			writeErr <- err
			return
		}
		writeErr <- nil
	}()

	digests := make(map[string]string, len(ordered))
	reader := bufio.NewReader(stdout)
	var readErr error
	for _, path := range ordered {
		digest, err := readCatFileRecord(reader)
		if err != nil {
			readErr = fmt.Errorf("read blob at Git head %q for path %q: %w", head, path, err)
			break
		}
		digests[path] = digest
	}
	if readErr != nil {
		// Reap the child and stop feeding it before surfacing the failure, so an
		// error path never leaks the batched process or its writer goroutine.
		if command.Process != nil {
			_ = command.Process.Kill()
		}
		_ = command.Wait()
		return nil, readErr
	}
	if err := command.Wait(); err != nil {
		if werr := <-writeErr; werr != nil {
			return nil, fmt.Errorf("write cat-file specs: %w", werr)
		}
		return nil, fmt.Errorf("git cat-file --batch: %w", err)
	}
	if werr := <-writeErr; werr != nil {
		return nil, fmt.Errorf("write cat-file specs: %w", werr)
	}
	return digests, nil
}

func readCatFileRecord(reader *bufio.Reader) (string, error) {
	header, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	header = strings.TrimSuffix(header, "\n")
	fields := strings.Split(header, " ")
	if len(fields) != 3 {
		return "", fmt.Errorf("unexpected record header %q", header)
	}
	if fields[1] != "blob" {
		return "", fmt.Errorf("record %q is not a blob", header)
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil || size < 0 {
		return "", fmt.Errorf("invalid blob size %q", fields[2])
	}
	content := make([]byte, size)
	if _, err := io.ReadFull(reader, content); err != nil {
		return "", err
	}
	if _, err := reader.ReadByte(); err != nil {
		return "", err
	}
	digest := sha256.Sum256(content)
	return fmt.Sprintf("%x", digest), nil
}

func mechanicalBlobPaths(ctx context.Context, repoRoot, head string) ([]string, error) {
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "ls-tree", "-r", "-z", "--full-tree", head)
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("list tracked blobs at Git head %q: %w", head, err)
	}
	var paths []string
	for _, record := range bytes.Split(output, []byte{0}) {
		parts := bytes.SplitN(record, []byte{'\t'}, 2)
		if len(parts) != 2 || !bytes.Contains(parts[0], []byte(" blob ")) {
			continue
		}
		path := string(parts[1])
		clean := cleanMechanicalPath(path)
		if !strings.Contains(path, "\n") && (clean == "" || clean != path) {
			return nil, fmt.Errorf("list tracked blobs at Git head %q: invalid path %q", head, path)
		}
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths, nil
}

func mechanicalBlockedCounts(document yaml.Node) (map[string]int, map[string]int, error) {
	counts := map[string]int{
		"rows_blocked_environment":  0,
		"rows_blocked_finding":      0,
		"rows_blocked_declared":     0,
		"rows_blocked_precondition": 0,
	}
	lines := make(map[string]int)
	if len(document.Content) == 0 || document.Content[0].Kind != yaml.MappingNode {
		return nil, nil, errors.New("YAML frontmatter must be a mapping")
	}
	mapping := document.Content[0]
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		key, value := mapping.Content[index], mapping.Content[index+1]
		if _, tracked := counts[key.Value]; !tracked {
			continue
		}
		if value.Kind != yaml.ScalarNode || value.Tag != "!!int" {
			return nil, nil, fmt.Errorf("%s must be a non-negative integer", key.Value)
		}
		count, err := strconv.Atoi(value.Value)
		if err != nil || count < 0 {
			return nil, nil, fmt.Errorf("%s must be a non-negative integer", key.Value)
		}
		counts[key.Value] = count
		lines[key.Value] = value.Line + 1
	}
	return counts, lines, nil
}

func detectMechanicalReportShape(result *MechanicalResult, report mechanicalReport) {
	lines := strings.Split(string(proofOutsideFences([]byte(strings.ReplaceAll(string(report.content), "\r\n", "\n")))), "\n")
	inBody := false
	sections := make(map[string]int)
	for index, line := range lines {
		if index > 0 && !inBody && line == "---" {
			inBody = true
			continue
		}
		if !inBody || !strings.HasPrefix(line, "## ") {
			continue
		}
		heading := strings.TrimSpace(line)
		if first, found := sections[heading]; found {
			addMechanicalFinding(result, MechanicalFinding{
				Code: CodeMechanicalReportShape, File: report.path, Line: index + 1,
				Detail: fmt.Sprintf("section %q repeats at lines %d and %d", heading, first, index+1),
				Fix:    "Keep one copy of the section and combine its evidence.",
			})
		} else {
			sections[heading] = index + 1
		}
	}
	if report.parseError != nil {
		addMechanicalFinding(result, MechanicalFinding{
			Code: CodeMechanicalReportShape, File: report.path, Line: 1,
			Detail: "report structure cannot be parsed: " + report.parseError.Error(),
			Fix:    "Repair the QA Report frontmatter and keep all three typed blocked-cause counts as non-negative integers.",
		})
	}
	if report.resultsBreak != nil {
		brk := *report.resultsBreak
		repair := brk.Repair()
		addMechanicalFinding(result, MechanicalFinding{
			Code: CodeMechanicalReportShape, File: report.path, Line: brk.Line,
			Detail: brk.Detail(),
			Fix:    strings.ToUpper(repair[:1]) + repair[1:] + ".",
		})
		return
	}
	actual := map[string]int{
		"rows_blocked_environment":  0,
		"rows_blocked_finding":      0,
		"rows_blocked_declared":     0,
		"rows_blocked_precondition": 0,
	}
	unparsed := map[string]int{
		"rows_blocked_environment": 0,
		"rows_blocked_finding":     0,
		"rows_blocked_declared":    0,
	}
	if len(report.rows) == 0 {
		addMechanicalFinding(result, MechanicalFinding{
			Code: CodeMechanicalReportShape, File: report.path, Line: 1,
			Detail: "Results table has no report rows",
			Fix:    "Materialize every planned QA row with one terminal status.",
		})
	}
	for _, row := range report.rows {
		status := strings.TrimSpace(row.status)
		lower := strings.ToLower(status)
		_, declared := spec.QADeclaredRowCriterion(status)
		switch {
		// The row a gate writes when a precondition stopped it before it built
		// a matrix: the bare blocked status no typed cause covers, with
		// provenance precondition. Both cells are read, because the status
		// alone says only that nothing was measured and the provenance alone
		// would let any status claim to be a refusal.
		case strings.EqualFold(row.provenance, spec.QAPreconditionRowProvenance):
			if lower != spec.QAPreconditionRowStatus {
				addMechanicalFinding(result, MechanicalFinding{
					Code: CodeMechanicalReportShape, File: report.path, Line: row.line,
					Detail: "row " + row.id + " has provenance " + spec.QAPreconditionRowProvenance +
						" with status " + strconv.Quote(status),
					Fix: "Record the precondition refusal as status " + spec.QAPreconditionRowStatus +
						" beside provenance " + spec.QAPreconditionRowProvenance + ".",
					RowHint: row.id,
				})
				continue
			}
			actual["rows_blocked_precondition"]++
		case lower == "pass", lower == "fail", lower == "skipped", strings.HasPrefix(lower, "carried (") && strings.HasSuffix(lower, ")"):
		case lower == "pending" || lower == "":
			addMechanicalFinding(result, MechanicalFinding{
				Code: CodeMechanicalReportShape, File: report.path, Line: row.line,
				Detail:  "row " + row.id + " remains pending instead of carrying a terminal status",
				Fix:     "Set row " + row.id + " to pass, fail, a typed blocked status, carried, or skipped.",
				RowHint: row.id,
			})
		case typedBlockedStatus(lower, "environment"):
			actual["rows_blocked_environment"]++
		case typedBlockedStatus(lower, "finding") && strings.Contains(lower, blockedCauseLiteral):
			actual["rows_blocked_finding"]++
		case typedBlockedStatus(lower, "finding"):
			unparsed["rows_blocked_finding"]++
			addMechanicalFinding(result, MechanicalFinding{
				Code: CodeMechanicalReportShape, File: report.path, Line: row.line,
				Detail:  "row " + row.id + " has a finding-typed blocked status without required literal \" — waits on \"",
				Fix:     "Add the required literal \" — waits on \" after the finding type.",
				RowHint: row.id,
			})
		case declared:
			actual["rows_blocked_declared"]++
		case strings.HasPrefix(lower, "blocked"):
			addMechanicalFinding(result, MechanicalFinding{
				Code: CodeMechanicalReportShape, File: report.path, Line: row.line,
				Detail:  "row " + row.id + " has a blocked cause outside environment, finding, or declared",
				Fix:     "Use blocked (environment: ...), blocked (finding: ...), or blocked (declared: ...).",
				RowHint: row.id,
			})
		default:
			addMechanicalFinding(result, MechanicalFinding{
				Code: CodeMechanicalReportShape, File: report.path, Line: row.line,
				Detail:  "row " + row.id + " has non-terminal status " + strconv.Quote(status),
				Fix:     "Replace the status with a terminal QA row status.",
				RowHint: row.id,
			})
		}
	}

	declared := map[string]int{
		"rows_blocked_environment": report.rowsBlockedEnvironment,
		"rows_blocked_finding":     report.rowsBlockedFinding,
		"rows_blocked_declared":    report.rowsBlockedDeclared,
	}
	if report.parseError != nil {
		// The frontmatter never parsed, so the declared counts and their line
		// numbers are unknown. The parse finding above already names the
		// repair; absence claims here would misdirect it.
		return
	}
	for _, field := range []string{"rows_blocked_environment", "rows_blocked_finding", "rows_blocked_declared"} {
		line := report.countLines[field]
		if line == 0 {
			line = 1
		}
		if _, present := report.countLines[field]; !present {
			addMechanicalFinding(result, MechanicalFinding{
				Code: CodeMechanicalReportShape, File: report.path, Line: line,
				Detail: field + " is absent from report frontmatter",
				Fix:    "Record all three typed blocked-cause counts in every closed report.",
			})
			continue
		}
		if declared[field] != actual[field] {
			if declared[field] == actual[field]+unparsed[field] {
				continue
			}
			addMechanicalCountMismatch(result, report, field, line, declared[field], actual[field])
		}
	}
	detectPreconditionCount(result, report, actual["rows_blocked_precondition"])
}

// detectPreconditionCount reconciles rows_blocked_precondition with the refusal
// rows the Results table actually carries. The field is required only of a
// report that records a refusal: every report closed before the refusal row
// existed declares three counts, and demanding a fourth from all of them would
// raise a fresh blocker on gates that never refused — the deadlock this row
// exists to end.
func detectPreconditionCount(result *MechanicalResult, report mechanicalReport, rows int) {
	const field = "rows_blocked_precondition"
	line, present := report.countLines[field]
	switch {
	case present:
		if report.rowsBlockedPrecondition != rows {
			addMechanicalCountMismatch(result, report, field, line, report.rowsBlockedPrecondition, rows)
		}
	case rows > 0:
		addMechanicalFinding(result, MechanicalFinding{
			Code: CodeMechanicalReportShape, File: report.path, Line: 1,
			Detail: field + " is absent from report frontmatter",
			Fix:    "Record " + field + " beside the precondition refusal row the gate wrote.",
		})
	}
}

func addMechanicalCountMismatch(result *MechanicalResult, report mechanicalReport, field string, line, declared, actual int) {
	if line < 1 {
		line = 1
	}
	addMechanicalFinding(result, MechanicalFinding{
		Code: CodeMechanicalReportShape, File: report.path, Line: line,
		Detail: fmt.Sprintf("%s is %d but the Results table contains %d matching rows", field, declared, actual),
		Fix:    "Set " + field + " to the exact number of matching typed blocked rows.",
	})
}

func detectMechanicalEvidencePaths(result *MechanicalResult, repoRoot string, report mechanicalReport) {
	reportDirectory := filepath.Dir(filepath.Join(repoRoot, filepath.FromSlash(report.path)))
	for _, row := range report.rows {
		for _, target := range mechanicalEvidenceTargets(row.evidence) {
			target = strings.TrimSpace(strings.Split(target, "#")[0])
			if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			if filepath.IsAbs(target) || strings.Contains(target, `\`) {
				addUnresolvedMechanicalEvidence(result, report, row, target)
				continue
			}
			base := reportDirectory
			switch {
			case strings.HasPrefix(target, "qa/"):
				base = filepath.Dir(reportDirectory)
			case strings.HasPrefix(target, "docs/"):
				base = repoRoot
			}
			resolved := filepath.Clean(filepath.Join(base, filepath.FromSlash(target)))
			relative, relErr := filepath.Rel(repoRoot, resolved)
			if relErr != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
				addUnresolvedMechanicalEvidence(result, report, row, target)
				continue
			}
			info, err := os.Stat(resolved)
			if err == nil && !info.IsDir() {
				continue
			}
			addUnresolvedMechanicalEvidence(result, report, row, target)
		}
	}
}

type mechanicalEvidenceEntry struct {
	mode   string
	object string
	path   string
}

func detectMechanicalEvidenceScratchState(ctx context.Context, result *MechanicalResult, repoRoot string, report mechanicalReport) error {
	evidenceRoot := cleanMechanicalPath(filepath.ToSlash(filepath.Join(filepath.Dir(filepath.FromSlash(report.path)), "evidence")))
	entries, err := mechanicalTrackedEvidence(ctx, repoRoot, evidenceRoot)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		resolved, ok := resolveRepositoryPath(repoRoot, evidenceRoot)
		if !ok {
			addMechanicalSkip(result, DetectorMechanicalEvidencePath, evidenceRoot)
			return nil
		}
		info, statErr := os.Stat(resolved)
		if errors.Is(statErr, os.ErrNotExist) || statErr == nil && !info.IsDir() {
			addMechanicalSkip(result, DetectorMechanicalEvidencePath, evidenceRoot)
			return nil
		}
		if statErr != nil {
			return fmt.Errorf("inspect mechanical evidence directory %q: %w", resolved, statErr)
		}
		return nil
	}

	for _, entry := range entries {
		switch entry.mode {
		case "160000":
			addMechanicalEvidenceScratchFinding(result, entry.path, "gitlink")
		case "100644", "100755":
			readable, err := mechanicalBlobIsReadableEvidence(ctx, repoRoot, entry.object)
			if err != nil {
				return fmt.Errorf("inspect mechanical evidence %q: %w", entry.path, err)
			}
			if !readable {
				addMechanicalEvidenceScratchFinding(result, entry.path, "non-image binary")
			}
		}
	}
	return nil
}

func mechanicalTrackedEvidence(ctx context.Context, repoRoot, evidenceRoot string) ([]mechanicalEvidenceEntry, error) {
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "ls-files", "--stage", "-z", "--", evidenceRoot)
	output, err := command.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("list tracked mechanical evidence under %q: %w: %s", evidenceRoot, err, strings.TrimSpace(string(output)))
	}
	var entries []mechanicalEvidenceEntry
	for _, raw := range bytes.Split(output, []byte{0}) {
		if len(raw) == 0 {
			continue
		}
		header, rawPath, ok := bytes.Cut(raw, []byte{'\t'})
		fields := bytes.Fields(header)
		if !ok || len(fields) != 3 {
			return nil, fmt.Errorf("parse tracked mechanical evidence entry %q", raw)
		}
		path := string(rawPath)
		clean := cleanMechanicalPath(path)
		if clean == "" || clean != path || (clean != evidenceRoot && !strings.HasPrefix(clean, evidenceRoot+"/")) {
			return nil, fmt.Errorf("tracked mechanical evidence path escapes %q: %q", evidenceRoot, path)
		}
		if string(fields[2]) != "0" {
			continue
		}
		entries = append(entries, mechanicalEvidenceEntry{
			mode:   string(fields[0]),
			object: string(fields[1]),
			path:   path,
		})
	}
	return entries, nil
}

func mechanicalBlobIsReadableEvidence(ctx context.Context, repoRoot, object string) (bool, error) {
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "cat-file", "blob", object)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	stdout, err := command.StdoutPipe()
	if err != nil {
		return false, fmt.Errorf("open git blob %s: %w", object, err)
	}
	if err := command.Start(); err != nil {
		return false, fmt.Errorf("start git blob %s: %w", object, err)
	}
	probe := make([]byte, EvidenceProbeBytes)
	n, readErr := io.ReadFull(stdout, probe)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		_ = command.Wait()
		return false, fmt.Errorf("read git blob %s: %w", object, readErr)
	}
	if _, err := io.Copy(io.Discard, stdout); err != nil {
		_ = command.Wait()
		return false, fmt.Errorf("drain git blob %s: %w", object, err)
	}
	if err := command.Wait(); err != nil {
		return false, fmt.Errorf("git cat-file blob %s: %w: %s", object, err, strings.TrimSpace(stderr.String()))
	}
	return ReadableEvidence(probe[:n]), nil
}

func addMechanicalEvidenceScratchFinding(result *MechanicalResult, path, kind string) {
	addMechanicalFinding(result, MechanicalFinding{
		Code:   CodeMechanicalEvidencePath,
		File:   path,
		Line:   1,
		Detail: "tracked evidence path " + path + " is a " + kind,
		Fix:    "Remove the gate's scratch state from the Spec evidence directory and keep only text, PNG, JPEG or SVG artifacts.",
	})
}

func mechanicalEvidenceTargets(value string) []string {
	seen := make(map[string]bool)
	var targets []string
	add := func(target string) {
		target = strings.TrimSpace(target)
		if target == "" || seen[target] {
			return
		}
		seen[target] = true
		targets = append(targets, target)
	}
	for _, match := range markdownLinkTargetPattern.FindAllStringSubmatch(value, -1) {
		add(match[1])
	}
	for _, match := range evidencePathPattern.FindAllStringSubmatch(value, -1) {
		add(match[1])
	}
	for _, match := range backtickPattern.FindAllStringSubmatch(value, -1) {
		if evidencePathPattern.MatchString(match[1]) {
			add(match[1])
		}
	}
	return targets
}

func typedBlockedStatus(status, cause string) bool {
	prefix := "blocked (" + cause + ":"
	return strings.HasPrefix(status, prefix) && strings.HasSuffix(status, ")") && strings.TrimSpace(status[len(prefix):len(status)-1]) != ""
}

func addUnresolvedMechanicalEvidence(result *MechanicalResult, report mechanicalReport, row mechanicalReportRow, target string) {
	addMechanicalFinding(result, MechanicalFinding{
		Code: CodeMechanicalEvidencePath, File: report.path, Line: row.line,
		Detail:  "row " + row.id + " cites unresolved evidence path " + target,
		Fix:     "Create the cited evidence artifact or update the row to its resolving report-relative path.",
		RowHint: row.id,
	})
}

func mechanicalCommitExists(ctx context.Context, repoRoot, sha string) (bool, error) {
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "cat-file", "-e", sha+"^{commit}")
	output, err := command.CombinedOutput()
	if err == nil {
		return true, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return false, nil
	}
	return false, fmt.Errorf("inspect Git commit %q: %w: %s", sha, err, strings.TrimSpace(string(output)))
}

func mechanicalChangedPaths(ctx context.Context, repoRoot, sha string) ([]string, error) {
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "diff-tree", "--no-commit-id", "--name-only", "-r", "--root", sha)
	output, err := command.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(bytes.TrimSpace(exitErr.Stderr)) > 0 {
			return nil, fmt.Errorf("read changed paths for Git commit %q: %w: %s", sha, err, bytes.TrimSpace(exitErr.Stderr))
		}
		return nil, fmt.Errorf("read changed paths for Git commit %q: %w", sha, err)
	}
	var paths []string
	for _, line := range strings.Split(string(output), "\n") {
		if clean := cleanMechanicalPath(line); clean != "" {
			paths = append(paths, clean)
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func mechanicalIsAncestor(ctx context.Context, repoRoot, ancestor, descendant string) (bool, error) {
	command := exec.CommandContext(ctx, "git", "-C", repoRoot, "merge-base", "--is-ancestor", ancestor, descendant)
	output, err := command.CombinedOutput()
	if err == nil {
		return true, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("compare Git commit order %q..%q: %w: %s", ancestor, descendant, err, strings.TrimSpace(string(output)))
}

func addMechanicalFinding(result *MechanicalResult, finding MechanicalFinding) {
	if finding.Line < 1 {
		finding.Line = 1
	}
	result.Findings = append(result.Findings, finding)
}

func addMechanicalSkip(result *MechanicalResult, detector, missing string) {
	result.Skips = append(result.Skips, MechanicalSkip{Detector: detector, MissingArtifact: missing})
}

// BlockedRows returns the matrix rows this finding explicitly names.
func (finding MechanicalFinding) BlockedRows() []string {
	rowID := strings.TrimSpace(finding.RowHint)
	if rowID == "" {
		return nil
	}
	return []string{rowID}
}

func materializeBlockedRows(result *MechanicalResult, matrix []mechanicalReportRow) {
	matrixRows := make(map[string]bool, len(matrix))
	for _, row := range matrix {
		matrixRows[strings.TrimSpace(row.id)] = true
	}

	seen := make(map[string]bool)
	for _, finding := range result.Findings {
		rows := finding.BlockedRows()
		if len(rows) == 0 && len(matrix) == 0 {
			rows = []string{finding.Code}
		}
		for _, rowID := range rows {
			rowID = strings.TrimSpace(rowID)
			if rowID == "" || len(matrix) > 0 && !matrixRows[rowID] {
				continue
			}
			key := rowID + "\x00" + finding.Code
			if seen[key] {
				continue
			}
			seen[key] = true
			result.Blocked = append(result.Blocked, BlockedRow{
				ID:          rowID,
				FindingCode: finding.Code,
				WaitingOn:   finding.Detail,
			})
		}
	}
}

func mechanicalResultBlocksMatrix(result MechanicalResult, matrix []mechanicalReportRow) bool {
	if result.PreconditionRefused || len(result.RepairFailures) > 0 {
		return true
	}
	if len(result.Findings) == 0 {
		return false
	}
	if len(matrix) == 0 {
		return true
	}

	blocked := make(map[string]bool, len(result.Blocked))
	for _, row := range result.Blocked {
		blocked[row.ID] = true
	}
	for _, row := range matrix {
		if !blocked[strings.TrimSpace(row.id)] {
			return false
		}
	}
	return true
}

// ReportShapeFindings applies only the existing report and evidence path checks.
func ReportShapeFindings(repoRoot, reportPath string) ([]MechanicalFinding, error) {
	report, present, err := loadMechanicalReport(repoRoot, reportPath)
	if err != nil {
		return nil, err
	}
	if !present {
		return nil, fmt.Errorf("QA Report %q is absent", reportPath)
	}
	var result MechanicalResult
	detectMechanicalReportShape(&result, report)
	detectMechanicalEvidencePaths(&result, repoRoot, report)
	return result.Findings, nil
}
