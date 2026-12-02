package spec

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"roundfix/internal/app"
)

// QA Report verdict values written by the qa-gate workflow.
const (
	VerdictPass    = "pass"
	VerdictFail    = "fail"
	VerdictPartial = "partial"
	VerdictPending = "pending"
)

// The exact Results-row values that identify the Pull Request coverage row a
// QA gate records before any Pull Request exists (ADR-0167).
const (
	QANoOpenPullRequestStatus = "blocked (environment: no open Pull Request)"
	QAPullRequestRowSource    = "Pull Request row"
)

// Results-row markers for outside evidence the Run sandbox could not reach
// or the Spec authorization kept offline.
const (
	QANetworkDeniedStatusPrefix = "blocked (environment: network denied: "
	QANetworkProhibitedStatus   = "blocked (environment: network prohibited by Spec authorization)"
	QAOutsideEvidenceRowSource  = "outside-evidence row"
)

// The Network-Prohibited Row's status form: the prefix, a subject that names
// what the Spec's own authorization forbids, and the fixed suffix. The
// canonical status QANetworkProhibitedStatus is this form with the subject
// "network".
const (
	QAProhibitedStatusPrefix    = "blocked (environment: "
	QAProhibitedStatusSuffix    = " prohibited by Spec authorization)"
	QAProhibitedSubjectMaxRunes = 80
)

// The terminal row a gate writes when it refuses at a precondition check. The
// gate stopped before it built its matrix, so it has no measured requirement
// to report; row 0 records the refusal itself, which keeps the Results table
// non-empty and names the stop as a refusal rather than as a measurement.
const (
	QAPreconditionRowID         = "0"
	QAPreconditionRowStatus     = "blocked"
	QAPreconditionRowProvenance = "precondition"
)

// The recorded stand-ins for a refusal whose cause the caller could not name.
// A refusal that cannot be written is the deadlock this shape exists to end,
// so an unnamed cause degrades to a placeholder a reader can see rather than
// to no report at all.
const (
	QAPreconditionCheckUnnamed     = "unnamed precondition check"
	QAPreconditionReasonUnrecorded = "reason not recorded"
)

// ErrNoQAReport reports that the Spec has no qa/qa-report-*.md yet.
var ErrNoQAReport = errors.New("no QA Report found")

// QADeclaredRow names a Results row and the criterion its declared status names.
type QADeclaredRow struct {
	ID, Criterion string
}

// QAReport is the validated verdict metadata callers need from a QA Report.
// Each blocked-row cause remains independent; absent counts are zero.
type QAReport struct {
	Verdict string
	// ResultsBreak records an orphan table line without preventing verdict reading.
	ResultsBreak *QAResultsBreak
	// Hollow reports have a Results section but record no QA row there or in
	// another table with a Status column. The zero value preserves the
	// eligibility of reports built in code and older reports without Results.
	Hollow bool
	// AuditingBinary and AuditorStaleness name the Roundfix that produced the
	// report and what it established about its age. They are optional so QA
	// Reports written before this metadata existed remain readable.
	AuditingBinary   string
	AuditorStaleness string
	// UserFlowBinary names the binary that exercised the public CLI rows. It
	// is optional so reports written before this field existed stay readable.
	UserFlowBinary               string
	RowsBlockedEnvironment       int
	RowsBlockedPrePullRequest    int
	RowsBlockedNetworkDenied     int
	RowsBlockedNetworkProhibited int
	RowsSkipped                  int
	RowsBlockedFinding           int
	RowsBlockedDeclared          int
	DeclaredRows                 []QADeclaredRow
	RowsBlockedPrecondition      int
	// Precondition is the refusal the report records, zero when the gate
	// reached its matrix. It is optional metadata: a report that names no
	// precondition is one that refused for none, not a report that is missing
	// something, so its absence never makes a verdict unreadable.
	Precondition PreconditionRefusal
}

// PreconditionRefusal is one QA gate stop at a precondition check: the name of
// the check that refused and the reason it gave. Both reach the report so a
// reader knows what was checked and why the gate never built its matrix, and
// both come back out of it, so the refusal a reader recovers is the one the
// gate recorded rather than a summary of it.
type PreconditionRefusal struct {
	CheckName string
	Reason    string
}

// WritePreconditionRefusalReport writes the whole QA Report of a gate that
// refused at a precondition check: verdict fail, one blocked-precondition row
// in the Results table, and the check and its reason in the frontmatter. The
// caller owns where the report lands and under which name; this contract owns
// its shape, so a refusal cannot be recorded as an empty matrix again.
func WritePreconditionRefusalReport(writer io.Writer, refusal PreconditionRefusal, evidence AuditorEvidence) error {
	check := qaRefusalValue(refusal.CheckName, QAPreconditionCheckUnnamed)
	reason := qaRefusalValue(refusal.Reason, QAPreconditionReasonUnrecorded)
	auditor := evidence.Binary
	if strings.TrimSpace(auditor.Version) == "" {
		auditor = app.Auditor()
	}
	auditorStaleness := auditor.StalenessLine(evidence.TreeVersion, evidence.Ancestry)

	var report strings.Builder
	report.WriteString("---\n")
	fmt.Fprintf(&report, "verdict: %s\n", VerdictFail)
	if commit := strings.TrimSpace(evidence.AuditedCommit); commit != "" {
		fmt.Fprintf(&report, "build: %s\n", strconv.Quote(commit))
	}
	fmt.Fprintf(&report, "auditing_binary: %s\n", strconv.Quote(auditor.String()))
	fmt.Fprintf(&report, "auditor_staleness: %s\n", strconv.Quote(auditorStaleness))
	// One refusal is one row, and every other cause stays explicitly zero:
	// a closed report carries all its typed counts even when they are empty.
	report.WriteString("rows_blocked_precondition: 1\n")
	report.WriteString("rows_blocked_environment: 0\n")
	report.WriteString("rows_blocked_finding: 0\n")
	report.WriteString("rows_blocked_declared: 0\n")
	fmt.Fprintf(&report, "precondition_check: %s\n", strconv.Quote(check))
	fmt.Fprintf(&report, "precondition_reason: %s\n", strconv.Quote(reason))
	report.WriteString("---\n\n# QA Report\n\n")

	report.WriteString("## Results\n\n")
	report.WriteString("| # | Status | Provenance |\n| - | --- | --- |\n")
	fmt.Fprintf(&report, "| %s | %s | %s |\n\n", QAPreconditionRowID, QAPreconditionRowStatus, QAPreconditionRowProvenance)

	// A list, never a second table: a markdown table outside the Results
	// section is read as more result rows, so prose that justifies the row
	// would become rows of its own.
	report.WriteString("## Precondition refusal\n\n")
	fmt.Fprintf(&report, "- check: %s\n", check)
	fmt.Fprintf(&report, "- reason: %s\n\n", reason)
	report.WriteString("The gate stopped at this check before it built its QA matrix, so no requirement was measured and the row above records the refusal itself.\n")

	if _, err := io.WriteString(writer, report.String()); err != nil {
		return fmt.Errorf("write precondition refusal QA Report: %w", err)
	}
	return nil
}

// qaRefusalValue names one refusal value, falling back when the caller named
// nothing.
func qaRefusalValue(value, fallback string) string {
	if line := qaRefusalLine(value); line != "" {
		return line
	}
	return fallback
}

// qaRefusalLine collapses a refusal value onto one line, so that writing it
// cannot break the frontmatter it goes into and reading it back yields the
// same one line the writer would have produced for it.
func qaRefusalLine(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// NewestQAReport returns the path of the newest qa/qa-report-*.md in the
// Spec directory. Report names are qa-report-YYYY-MM-DD.md for the first run
// of a date and qa-report-YYYY-MM-DD-NN.md for same-date reruns, so recency
// is the embedded date first and then the run sequence compared as a number:
// an unsuffixed report counts as sequence 1, which makes -02 newer than it
// and -10 newer than -02. Raw byte order would invert that pair, because "-"
// sorts before ".". A name whose suffix is not a number (the qa-gate's
// scope-or-build variant) carries no sequence, so it loses to every
// sequenced report of the same date but still beats every earlier date. A
// name with no valid date loses to every dated report and wins only when no
// report parses at all. Equal keys fall back to path order, so the result is
// always deterministic. Missing reports surface as ErrNoQAReport.
func NewestQAReport(specDir string) (string, error) {
	pattern := filepath.Join(specDir, "qa", "qa-report-*.md")
	reports, err := filepath.Glob(pattern)
	if err != nil {
		return "", fmt.Errorf("find QA Reports matching %q: %w", pattern, err)
	}
	if len(reports) == 0 {
		return "", fmt.Errorf("%w for Spec directory %q; run the qa-gate workflow to produce one", ErrNoQAReport, specDir)
	}
	return NewestQAReportFromPaths(reports)
}

// NewestQAReportFromPaths returns the newest path from a non-empty set of QA
// Report paths using the same filename recency contract as NewestQAReport.
// Callers that obtain paths from a Git tree use this helper so filesystem and
// historical-tree selection cannot drift.
func NewestQAReportFromPaths(reports []string) (string, error) {
	if len(reports) == 0 {
		return "", ErrNoQAReport
	}
	newest := parseQAReportName(reports[0])
	for _, report := range reports[1:] {
		if candidate := parseQAReportName(report); newest.olderThan(candidate) {
			newest = candidate
		}
	}
	return newest.path, nil
}

// qaReportName is the recency key of one qa/qa-report-*.md path.
type qaReportName struct {
	path string
	// date is the embedded YYYY-MM-DD, empty when the name carries no valid
	// date. The fixed-width form makes byte order date order.
	date string
	// sequenced reports the name carries a run sequence: absent (the first
	// run of the date) or an all-digit -NN suffix.
	sequenced bool
	// sequence is the run number within the date, 1 for an unsuffixed name.
	sequence int
}

// qaReportNamePrefix and qaReportNameSuffix bracket the date and the optional
// run suffix in a report file name.
const (
	qaReportNamePrefix = "qa-report-"
	qaReportNameSuffix = ".md"
	qaReportDateLayout = "2006-01-02"
)

// parseQAReportName derives the recency key of a report path. Names the
// qa-gate never writes stay parseable enough to order: an unrecognized run
// suffix drops the sequence, and an unrecognized date drops the date.
func parseQAReportName(path string) qaReportName {
	parsed := qaReportName{path: path}
	rest := filepath.Base(path)
	rest = strings.TrimPrefix(rest, qaReportNamePrefix)
	rest = strings.TrimSuffix(rest, qaReportNameSuffix)
	if len(rest) < len(qaReportDateLayout) {
		return parsed
	}
	date := rest[:len(qaReportDateLayout)]
	if _, err := time.Parse(qaReportDateLayout, date); err != nil {
		return parsed
	}
	parsed.date = date

	switch suffix := rest[len(qaReportDateLayout):]; {
	case suffix == "":
		// The day's first report sorts below every numeric sibling. It used to
		// be sequence 1, which `-01` also parses to, and the path-order
		// tie-break then picked the unsuffixed report over a newer one. -1
		// keeps that impossible for any suffix the contract can produce,
		// including `-00`.
		parsed.sequenced, parsed.sequence = true, -1
	case strings.HasPrefix(suffix, "-") && isDigits(suffix[1:]):
		sequence, err := strconv.Atoi(suffix[1:])
		if err != nil {
			return parsed
		}
		parsed.sequenced, parsed.sequence = true, sequence
	}
	return parsed
}

// olderThan reports whether name is less recent than other, ordering by date,
// then by presence of a run sequence, then by that sequence as a number, and
// finally by path so equal keys stay deterministic.
func (name qaReportName) olderThan(other qaReportName) bool {
	if name.date != other.date {
		return name.date < other.date
	}
	if name.sequenced != other.sequenced {
		return !name.sequenced
	}
	if name.sequenced && name.sequence != other.sequence {
		return name.sequence < other.sequence
	}
	return name.path < other.path
}

// isDigits reports whether value is a non-empty run of ASCII digits, the only
// form a QA Report run sequence takes.
func isDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

// QAVerdict reads and validates the verdict metadata from the newest
// qa/qa-report-*.md frontmatter in the Spec directory. Missing reports surface
// as ErrNoQAReport; unreadable or inconsistent metadata surfaces as
// QAReportError.
func QAVerdict(specDir string) (string, error) {
	report, err := ReadQAReport(specDir)
	if err != nil {
		return "", err
	}
	return report.Verdict, nil
}

// ReadQAReport reads and validates the verdict and typed blocked-row counts
// from the newest qa/qa-report-*.md in the Spec directory.
func ReadQAReport(specDir string) (QAReport, error) {
	newest, err := NewestQAReport(specDir)
	if err != nil {
		return QAReport{}, err
	}
	return ReadQAReportFile(newest)
}

// ReadQAReportFile reads and validates the verdict and typed blocked-row
// counts from one QA Report selected by the caller.
func ReadQAReportFile(path string) (QAReport, error) {
	return readQAReport(path)
}

// EnvironmentRowsNeedingOverride counts environment rows outside the three
// exempt kinds, capped by the frontmatter's environment count.
func (report QAReport) EnvironmentRowsNeedingOverride() int {
	if report.ResultsBreak != nil {
		return 0
	}
	return report.RowsBlockedEnvironment - min(report.RowsBlockedEnvironment,
		report.RowsBlockedPrePullRequest+report.RowsBlockedNetworkDenied+report.RowsBlockedNetworkProhibited)
}

// QAReportEligibility reports whether a parsed QA Report satisfies the
// shared QA eligibility policy. A partial qualifies only with exempt
// environment rows and covered declared rows, without findings or skips.
func QAReportEligibility(specDir string, report QAReport) error {
	if report.ResultsBreak != nil {
		return *report.ResultsBreak
	}
	if report.Verdict == VerdictPass {
		if report.Hollow {
			return fmt.Errorf("newest QA Report verdict is %q but records no QA row", report.Verdict)
		}
		return nil
	}
	if report.Verdict != VerdictPartial {
		return fmt.Errorf("newest QA Report verdict is %q; expected %q", report.Verdict, VerdictPass)
	}
	if report.RowsBlockedFinding > 0 {
		return fmt.Errorf("rows_blocked_finding is %d; expected 0", report.RowsBlockedFinding)
	}
	if outside := report.EnvironmentRowsNeedingOverride(); outside > 0 {
		if report.RowsBlockedNetworkProhibited > 0 {
			return fmt.Errorf("rows_blocked_environment is %d, %d outside the pre-PR Pull Request row and the network-denied and network-prohibited outside-evidence rows; expected 0 outside them", report.RowsBlockedEnvironment, outside)
		}
		if report.RowsBlockedNetworkDenied > 0 {
			return fmt.Errorf("rows_blocked_environment is %d, %d outside the pre-PR Pull Request row and network-denied outside-evidence rows; expected 0 outside them", report.RowsBlockedEnvironment, outside)
		}
		if report.RowsBlockedPrePullRequest == 0 {
			return fmt.Errorf("rows_blocked_environment is %d; expected 0", report.RowsBlockedEnvironment)
		}
		return fmt.Errorf(
			"rows_blocked_environment is %d, %d outside the pre-PR Pull Request row; expected 0 outside it",
			report.RowsBlockedEnvironment,
			outside,
		)
	}
	if report.RowsSkipped > 0 {
		return fmt.Errorf("partial records %d skipped row(s); a qualifying partial records none", report.RowsSkipped)
	}
	if report.RowsBlockedDeclared > 0 {
		declarations, err := Unreachable(specDir)
		if err != nil {
			return fmt.Errorf("read unreachable acceptance declarations: %w", err)
		}
		var unmatched []string
		for _, row := range report.DeclaredRows {
			matched := false
			for _, declaration := range declarations {
				for _, criterion := range declaration.Criteria {
					if CriterionNamed(criterion, row.Criterion) {
						matched = true
						break
					}
				}
				if matched {
					break
				}
			}
			if !matched {
				unmatched = append(unmatched, fmt.Sprintf("declared-blocked row %s (%q)", row.ID, row.Criterion))
			}
		}
		matched := len(report.DeclaredRows) > 0 && len(unmatched) == 0 && report.RowsBlockedDeclared <= len(report.DeclaredRows)
		if !matched && report.RowsBlockedDeclared > len(declarations) {
			plural := ""
			if len(declarations) != 1 {
				plural = "s"
			}
			refusal := fmt.Sprintf(
				"rows_blocked_declared is %d, but Spec declares %d unreachable acceptance%s; shortfall is %d",
				report.RowsBlockedDeclared,
				len(declarations),
				plural,
				report.RowsBlockedDeclared-len(declarations),
			)
			if len(unmatched) > 0 {
				refusal += "; no declaration names " + strings.Join(unmatched, ", ")
			}
			return errors.New(refusal)
		}
	}
	if report.RowsBlockedPrePullRequest == 0 && report.RowsBlockedNetworkDenied == 0 && report.RowsBlockedNetworkProhibited == 0 && report.RowsBlockedDeclared == 0 {
		return fmt.Errorf("newest QA Report verdict is %q; expected %q", report.Verdict, VerdictPass)
	}
	if report.Hollow {
		return fmt.Errorf("newest QA Report verdict is %q but records no QA row", report.Verdict)
	}
	return nil
}

func readQAReport(path string) (QAReport, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return QAReport{}, QAReportError{Path: path, Err: err}
	}
	frontmatterBytes, body, err := splitQAReportFrontmatter(content)
	if err != nil {
		return QAReport{}, QAReportError{Path: path, Err: err}
	}
	var frontmatter struct {
		Verdict                 string    `yaml:"verdict"`
		AuditingBinary          string    `yaml:"auditing_binary"`
		AuditorStaleness        string    `yaml:"auditor_staleness"`
		UserFlowBinary          string    `yaml:"user_flow_binary"`
		RowsBlockedEnvironment  yaml.Node `yaml:"rows_blocked_environment"`
		RowsBlockedFinding      yaml.Node `yaml:"rows_blocked_finding"`
		RowsBlockedDeclared     yaml.Node `yaml:"rows_blocked_declared"`
		RowsBlockedPrecondition yaml.Node `yaml:"rows_blocked_precondition"`
		PreconditionCheck       string    `yaml:"precondition_check"`
		PreconditionReason      string    `yaml:"precondition_reason"`
	}
	if err := yaml.Unmarshal(frontmatterBytes, &frontmatter); err != nil {
		return QAReport{}, QAReportError{Path: path, Err: err}
	}
	rowsBlockedEnvironment, err := qaBlockedCount(frontmatter.RowsBlockedEnvironment, "rows_blocked_environment")
	if err != nil {
		return QAReport{}, QAReportError{Path: path, Err: err}
	}
	rowsBlockedFinding, err := qaBlockedCount(frontmatter.RowsBlockedFinding, "rows_blocked_finding")
	if err != nil {
		return QAReport{}, QAReportError{Path: path, Err: err}
	}
	rowsBlockedDeclared, err := qaBlockedCount(frontmatter.RowsBlockedDeclared, "rows_blocked_declared")
	if err != nil {
		return QAReport{}, QAReportError{Path: path, Err: err}
	}
	rowsBlockedPrecondition, err := qaBlockedCount(frontmatter.RowsBlockedPrecondition, "rows_blocked_precondition")
	if err != nil {
		return QAReport{}, QAReportError{Path: path, Err: err}
	}
	// The refusal is read exactly as the report recorded it: an absent check or
	// reason stays empty rather than becoming the writer's placeholder, so a
	// reader can tell a refusal whose cause was unnamed from one that was never
	// written down.
	results := ReadQAResults(path, content)
	var prePullRequest, networkDenied, networkProhibited, skipped int
	var declaredRows []QADeclaredRow
	if results.Break == nil {
		for _, table := range results.StatusTables() {
			statusColumn := -1
			provenanceColumn := -1
			for column, cell := range table.Header {
				switch {
				case strings.EqualFold(strings.TrimSpace(cell), "Status"):
					statusColumn = column
				case strings.EqualFold(strings.TrimSpace(cell), "Provenance"):
					provenanceColumn = column
				}
			}

			for _, row := range table.Rows {
				cells := row.Cells
				if statusColumn >= 0 && statusColumn < len(cells) {
					status := strings.TrimSpace(cells[statusColumn])
					if criterion, ok := QADeclaredRowCriterion(status); ok {
						declaredRows = append(declaredRows, QADeclaredRow{ID: cells[0], Criterion: criterion})
					}
					if strings.EqualFold(status, "skipped") {
						skipped++
					}
					if provenanceColumn >= 0 && provenanceColumn < len(cells) {
						provenance := cells[provenanceColumn]
						if status == QANoOpenPullRequestStatus && qaReportProvenanceNames(provenance, QAPullRequestRowSource) {
							prePullRequest++
						}
						if _, ok := qaProhibitedRowSubject(status); ok && qaReportProvenanceNames(provenance, QAOutsideEvidenceRowSource) {
							networkProhibited++
						} else if strings.HasPrefix(status, QANetworkDeniedStatusPrefix) && strings.HasSuffix(status, ")") &&
							strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(status, QANetworkDeniedStatusPrefix), ")")) != "" &&
							qaReportProvenanceNames(provenance, QAOutsideEvidenceRowSource) {
							networkDenied++
						}
					}
				}
			}
		}
	}
	report := QAReport{
		Verdict:                      frontmatter.Verdict,
		ResultsBreak:                 results.Break,
		Hollow:                       qaReportHollow(body),
		AuditingBinary:               frontmatter.AuditingBinary,
		AuditorStaleness:             frontmatter.AuditorStaleness,
		UserFlowBinary:               frontmatter.UserFlowBinary,
		RowsBlockedEnvironment:       rowsBlockedEnvironment,
		RowsBlockedPrePullRequest:    prePullRequest,
		RowsBlockedNetworkDenied:     networkDenied,
		RowsBlockedNetworkProhibited: networkProhibited,
		RowsSkipped:                  skipped,
		RowsBlockedFinding:           rowsBlockedFinding,
		RowsBlockedDeclared:          rowsBlockedDeclared,
		DeclaredRows:                 declaredRows,
		RowsBlockedPrecondition:      rowsBlockedPrecondition,
		Precondition: PreconditionRefusal{
			CheckName: qaRefusalLine(frontmatter.PreconditionCheck),
			Reason:    qaRefusalLine(frontmatter.PreconditionReason),
		},
	}
	switch report.Verdict {
	case VerdictPass:
		if report.RowsBlockedFinding > 0 {
			return QAReport{}, QAReportError{
				Path: path,
				Err:  fmt.Errorf("rows_blocked_finding must be zero when verdict is %q", VerdictPass),
			}
		}
		if report.RowsBlockedDeclared > 0 {
			return QAReport{}, QAReportError{
				Path: path,
				Err:  fmt.Errorf("rows_blocked_declared must be zero when verdict is %q", VerdictPass),
			}
		}
		// A gate that refused at a precondition measured no requirement, so a
		// pass it claims describes nothing that ran.
		if report.RowsBlockedPrecondition > 0 {
			return QAReport{}, QAReportError{
				Path: path,
				Err:  fmt.Errorf("rows_blocked_precondition must be zero when verdict is %q", VerdictPass),
			}
		}
		return report, nil
	case VerdictFail, VerdictPartial, VerdictPending:
		return report, nil
	case "":
		return QAReport{}, QAReportError{Path: path, Err: errors.New("frontmatter has no verdict field")}
	default:
		return QAReport{}, QAReportError{Path: path, Err: fmt.Errorf("unsupported verdict %q", report.Verdict)}
	}
}

// splitQAReportFrontmatter applies the same line-exact bounds as the awk
// reader rendered by DerivedQAVerification. The shared splitFrontmatter keeps
// its existing contract for every non-QA artifact.
func splitQAReportFrontmatter(content []byte) ([]byte, []byte, error) {
	lines := strings.Split(string(content), "\n")
	if lines[0] != "---" {
		return nil, nil, errors.New(`QA Report front matter must open with a "---" first line`)
	}

	closing := -1
	for index := 1; index < len(lines); index++ {
		if lines[index] == "---" {
			closing = index
			break
		}
	}
	if closing < 0 {
		return nil, nil, errors.New(`QA Report front matter has no closing "---" line`)
	}
	if closing == 1 {
		return nil, nil, errors.New("QA Report front matter is empty")
	}

	verdictLines := 0
	verdict := ""
	for _, line := range lines[1:closing] {
		if !strings.HasPrefix(line, "verdict:") {
			continue
		}
		verdictLines++
		verdict = strings.Trim(line[len("verdict:"):], " \t\r\n\f\v")
	}
	if verdictLines == 0 {
		return nil, nil, errors.New("frontmatter has no verdict field")
	}
	if verdictLines != 1 {
		return nil, nil, fmt.Errorf(`QA Report front matter has %d "verdict:" lines; expected exactly 1`, verdictLines)
	}
	if verdict == "" {
		return nil, nil, errors.New("frontmatter has no verdict field")
	}

	frontmatter := []byte(strings.Join(lines[1:closing], "\n"))
	var document yaml.Node
	if err := yaml.Unmarshal(frontmatter, &document); err != nil {
		return nil, nil, err
	}
	var checkKeys func(*yaml.Node) error
	checkKeys = func(node *yaml.Node) error {
		if node.Kind == yaml.MappingNode {
			seen := make(map[string]bool)
			for index := 0; index+1 < len(node.Content); index += 2 {
				key := node.Content[index].Value
				if seen[key] {
					return fmt.Errorf("QA Report front matter repeats key %q", key)
				}
				seen[key] = true
			}
		}
		for _, child := range node.Content {
			if err := checkKeys(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := checkKeys(&document); err != nil {
		return nil, nil, err
	}
	keys := make(map[string]bool)
	if len(document.Content) > 0 && document.Content[0].Kind == yaml.MappingNode {
		for index := 0; index+1 < len(document.Content[0].Content); index += 2 {
			keys[document.Content[0].Content[index].Value] = true
		}
	}
	betweenDelimiters := false
	for index := closing + 1; index < len(lines); index++ {
		if lines[index] == "---" {
			betweenDelimiters = true
			continue
		}
		if key, _, ok := strings.Cut(lines[index], ":"); betweenDelimiters && ok && keys[key] {
			return nil, nil, fmt.Errorf("QA Report body has a second front matter block at line %d (key %q)", index+1, key)
		}
	}
	body := []byte(strings.Join(lines[closing+1:], "\n"))
	return frontmatter, body, nil
}

// qaReportHollow reports whether a QA Report opened a Results section but
// recorded no data row in that section or in any other table with a Status
// column. Results stays active through deeper headings and ends only at the
// next level-one or level-two heading.
func qaReportHollow(body []byte) bool {
	lines := strings.Split(string(body), "\n")
	hasResults := false
	inResults := false
	inFence := false
	fence := ""

	for index := 0; index < len(lines); {
		trimmed := strings.TrimSpace(lines[index])
		if marker, ok := markdownFenceMarker(trimmed); ok {
			if !inFence {
				inFence = true
				fence = marker
			} else if marker == fence {
				inFence = false
				fence = ""
			}
			index++
			continue
		}
		if inFence {
			index++
			continue
		}

		if depth, heading, ok := markdownHeading(trimmed); ok {
			if depth <= 2 {
				inResults = depth == 2 && heading == "Results"
				if inResults {
					hasResults = true
				}
			}
			index++
			continue
		}

		header := markdownTableCells(lines[index])
		if len(header) == 0 || index+1 >= len(lines) || !markdownTableSeparator(markdownTableCells(lines[index+1])) {
			index++
			continue
		}

		statusTable := false
		for _, cell := range header {
			if strings.EqualFold(cell, "Status") {
				statusTable = true
				break
			}
		}
		index += 2
		for index < len(lines) {
			cells := markdownTableCells(lines[index])
			if len(cells) == 0 {
				break
			}
			if !markdownTableSeparator(cells) && (inResults || statusTable) {
				return false
			}
			index++
		}
	}
	return hasResults
}

// qaProhibitedRowSubject returns the subject of a status in the
// Network-Prohibited Row's form: non-empty after trimming, at most
// QAProhibitedSubjectMaxRunes Unicode code points, and free of parentheses.
func qaProhibitedRowSubject(status string) (string, bool) {
	if !strings.HasPrefix(status, QAProhibitedStatusPrefix) || !strings.HasSuffix(status, QAProhibitedStatusSuffix) {
		return "", false
	}
	subject := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(status, QAProhibitedStatusPrefix), QAProhibitedStatusSuffix))
	if subject == "" || utf8.RuneCountInString(subject) > QAProhibitedSubjectMaxRunes || strings.ContainsAny(subject, "()") {
		return "", false
	}
	return subject, true
}

func qaReportProvenanceNames(provenance, source string) bool {
	items := strings.FieldsFunc(provenance, func(char rune) bool {
		return char == ';' || char == ','
	})
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == source || strings.HasPrefix(item, source+" ") || strings.HasPrefix(item, source+":") || strings.HasPrefix(item, source+"(") {
			return true
		}
	}
	return false
}

func markdownHeading(line string) (int, string, bool) {
	depth := 0
	for depth < len(line) && line[depth] == '#' {
		depth++
	}
	if depth == 0 || depth > 6 || depth == len(line) || (line[depth] != ' ' && line[depth] != '\t') {
		return 0, "", false
	}
	heading := strings.TrimSpace(line[depth:])
	if closing := strings.LastIndex(heading, " #"); closing >= 0 && strings.Trim(heading[closing:], " #\t") == "" {
		heading = strings.TrimSpace(heading[:closing])
	}
	return depth, heading, true
}

func markdownFenceMarker(line string) (string, bool) {
	if strings.HasPrefix(line, "```") {
		return "```", true
	}
	if strings.HasPrefix(line, "~~~") {
		return "~~~", true
	}
	return "", false
}

// qaBlockedCount reads one optional typed blocked-cause count. An absent field
// is zero; a present field must be a non-negative YAML integer scalar.
func qaBlockedCount(node yaml.Node, field string) (int, error) {
	if node.Kind == 0 {
		return 0, nil
	}
	if node.Kind != yaml.ScalarNode || node.Tag != "!!int" {
		return 0, fmt.Errorf("cannot unmarshal %s as a non-negative integer", field)
	}
	var count int
	if err := node.Decode(&count); err != nil {
		return 0, fmt.Errorf("cannot unmarshal %s as a non-negative integer: %w", field, err)
	}
	if count < 0 {
		return 0, fmt.Errorf("%s must be a non-negative integer", field)
	}
	return count, nil
}

// QADeclaredRowCriterion reads the criterion of a typed declared-blocked status.
func QADeclaredRowCriterion(status string) (string, bool) {
	const prefix = "blocked (declared:"
	if !strings.HasPrefix(strings.ToLower(status), prefix) || !strings.HasSuffix(status, ")") {
		return "", false
	}
	criterion := strings.TrimSpace(status[len(prefix) : len(status)-1])
	return criterion, criterion != ""
}

// CriterionNamed matches normalized criterion text or its leading label.
func CriterionNamed(declared, row string) bool {
	normalize := func(text string) string {
		text = strings.ReplaceAll(text, "`", "")
		return strings.ToLower(strings.TrimRight(strings.Join(strings.Fields(text), " "), ". "))
	}
	declared, row = normalize(declared), normalize(row)
	if row == "" {
		return false
	}
	if declared == row {
		return true
	}
	for _, separator := range []string{",", ":", ";", ".", " (", " —", " - "} {
		if strings.HasPrefix(declared, row+separator) {
			return true
		}
	}
	return false
}
