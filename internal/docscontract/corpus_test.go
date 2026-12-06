// Suite: repository markdown corpus contracts
// Invariant: the active Spec corpus, and the repository guides it cites, stay
// consistent under the shipped checker; nothing under _archived is asserted.
// Boundary IN: real repository markdown under docs/ and the public
// speccheck.Check API.
// Boundary OUT: fixture-based detector unit tests, which stay in
// internal/speccheck.

// The docscontract tag keeps this invalidation domain out of go test ./...;
// The selective gate runs it by its Contract Relevance; make verify-docs still runs it.
//go:build docscontract

//verify:always

package docscontract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"roundfix/internal/spec"
	"roundfix/internal/speccheck"
)

// maxCorpusCheckOperationsPerSpec bounds the sweep to one Check per Spec.
const maxCorpusCheckOperationsPerSpec = 1

func TestCheckCorpusGolden(t *testing.T) {
	repoRoot := characterizationRepositoryRoot(t)
	activeRoot := filepath.Join(repoRoot, "docs", "specs")
	want := readCorpusGolden(t)

	// Archived Specs are historical and are never validated: only the active
	// corpus is swept, where a changed count is a consistency regression.
	active := sharedCorpusSweep(t, activeRoot, repoRoot).counts

	if !reflect.DeepEqual(active, want.Active) {
		actual, err := json.MarshalIndent(active, "", "  ")
		if err != nil {
			t.Fatalf("render active corpus counts: %v", err)
		}
		t.Errorf("active Spec corpus finding counts changed; inspect the consistency regression or intentional detector change, then deliberately update testdata/corpus-golden.json:\n%s", actual)
	}
}

func TestCheckCorpusBudget(t *testing.T) {
	// Operation counts are load-independent, so this check no longer needs a dedicated-run guard.
	repoRoot := characterizationRepositoryRoot(t)
	activeRoot := filepath.Join(repoRoot, "docs", "specs")

	sweep := sharedCorpusSweep(t, activeRoot, repoRoot)
	work := sweep.work
	elapsed := sweep.elapsed
	t.Logf(
		"active Spec corpus sweep completed in %s; work: %d Check operations across %d Specs (budget: at most %d Check operation per Spec)",
		elapsed,
		work.checkOperations,
		work.specs,
		maxCorpusCheckOperationsPerSpec,
	)

	if work.specs == 0 {
		// Zero measured Specs means either a broken sweep or an empty active
		// set, and only the first is a defect. The repository reached the
		// second state on 2026-08-12, when the last active Spec archived.
		entries, err := os.ReadDir(activeRoot)
		if err != nil {
			t.Fatalf("read active Spec Root: %v", err)
		}
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), "_") {
				continue
			}
			if _, err := os.Stat(filepath.Join(activeRoot, entry.Name(), "_prd.md")); err == nil {
				t.Fatalf("active Spec corpus sweep measured no Specs while %s carries one", entry.Name())
			}
		}
		t.Log("active Spec Root holds no Spec; the sweep is correctly empty")
		return
	}
	maxCheckOperations := work.specs * maxCorpusCheckOperationsPerSpec
	if work.checkOperations > maxCheckOperations {
		t.Errorf(
			"full Spec corpus sweep performed %d Check operations across %d Specs, want at most %d",
			work.checkOperations,
			work.specs,
			maxCheckOperations,
		)
	}
}

func TestCheckActiveCorpusHasNoErrors(t *testing.T) {
	repoRoot := characterizationRepositoryRoot(t)
	specsRoot := filepath.Join(repoRoot, "docs", "specs")
	active, err := spec.ListActive(specsRoot)
	if err != nil {
		t.Fatalf("list active Specs: %v", err)
	}

	sweep := sharedCorpusSweep(t, specsRoot, repoRoot)
	for _, activeSpec := range active {
		result, checked := sweep.results[activeSpec.Slug]
		var err error
		if !checked {
			result, err = speccheck.Check(specsRoot, repoRoot, activeSpec.Slug)
		}
		if err != nil {
			t.Errorf("%s: check active Spec: %v", activeSpec.Slug, err)
			continue
		}
		for _, finding := range result.Findings {
			switch finding.Severity {
			case speccheck.SeverityError:
				t.Errorf("%s: %s: %s", activeSpec.Slug, finding.Code, finding.Summary)
			case speccheck.SeverityGap:
				t.Logf("%s: %s gap remains visible: %s", activeSpec.Slug, finding.Code, finding.Summary)
			}
		}
	}
}

type corpusGolden struct {
	Schema string         `json:"schema"`
	Update string         `json:"update"`
	Active map[string]int `json:"active"`
}

type corpusSweepWork struct {
	specs           int
	checkOperations int
}

func characterizationRepositoryRoot(t *testing.T) string {
	t.Helper()

	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller could not locate the repository")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(testFile), "..", ".."))
}

func readCorpusGolden(t *testing.T) corpusGolden {
	t.Helper()

	path := filepath.Join("testdata", "corpus-golden.json")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read corpus golden %q: %v", path, err)
	}
	var golden corpusGolden
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&golden); err != nil {
		t.Fatalf("parse corpus golden %q: %v", path, err)
	}
	if golden.Schema != "roundfix-speccheck-corpus/v2" || strings.TrimSpace(golden.Update) == "" {
		t.Fatalf("corpus golden %q must declare its schema and update path", path)
	}
	return golden
}

type corpusSweep struct {
	slugs   []string
	results map[string]speccheck.Result
	counts  map[string]int
	work    corpusSweepWork
	elapsed time.Duration
	err     error
}

// corpusSweeps stores one once-only computation per (specsRoot, repoRoot).
// Published sweeps are immutable, including their errors.
var corpusSweeps sync.Map

func sharedCorpusSweep(t *testing.T, specsRoot, repoRoot string) *corpusSweep {
	t.Helper()

	compute, _ := corpusSweeps.LoadOrStore([2]string{specsRoot, repoRoot}, sync.OnceValue(func() *corpusSweep {
		return sweepCorpus(specsRoot, repoRoot)
	}))
	sweep := compute.(func() *corpusSweep)()
	if sweep.err != nil {
		t.Fatal(sweep.err)
	}
	return sweep
}

func sweepCorpus(specsRoot, repoRoot string) *corpusSweep {
	started := time.Now()
	sweep := &corpusSweep{
		results: make(map[string]speccheck.Result),
		counts:  make(map[string]int, len(corpusFindingCodes)),
	}
	defer func() { sweep.elapsed = time.Since(started) }()

	for _, code := range corpusFindingCodes {
		sweep.counts[code] = 0
	}
	entries, err := os.ReadDir(specsRoot)
	if err != nil {
		sweep.err = fmt.Errorf("read Spec corpus %q: %w", specsRoot, err)
		return sweep
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), "_") {
			continue
		}
		if _, err := os.Stat(filepath.Join(specsRoot, entry.Name(), "_prd.md")); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			sweep.err = fmt.Errorf("inspect Spec %q: %w", entry.Name(), err)
			return sweep
		}
		sweep.work.specs++
		result, err := checkCorpusSpec(specsRoot, repoRoot, entry.Name(), &sweep.work)
		if err != nil {
			sweep.err = fmt.Errorf("Check(%q) in corpus %q: %w", entry.Name(), specsRoot, err)
			return sweep
		}
		sweep.slugs = append(sweep.slugs, entry.Name())
		sweep.results[entry.Name()] = result
		for _, finding := range result.Findings {
			if _, known := sweep.counts[finding.Code]; !known {
				sweep.err = fmt.Errorf("Check(%q) returned uncharacterized code %q", entry.Name(), finding.Code)
				return sweep
			}
			sweep.counts[finding.Code]++
		}
	}
	return sweep
}

func TestTheCorpusTestsCheckEachSpecOncePerProcess(t *testing.T) {
	t.Parallel()

	repoRoot := t.TempDir()
	specsRoot := writeLoopOrderCarrier(t, repoRoot)
	const secondSlug = "loop-order-second"
	secondDir := filepath.Join(specsRoot, secondSlug)
	if err := os.MkdirAll(secondDir, 0o755); err != nil {
		t.Fatalf("create second fixture Spec: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(specsRoot, loopOrderCarrierSlug, "_prd.md"))
	if err != nil {
		t.Fatalf("read fixture PRD: %v", err)
	}
	content = bytes.ReplaceAll(content, []byte(loopOrderCarrierSlug), []byte(secondSlug))
	if err := os.WriteFile(filepath.Join(secondDir, "_prd.md"), content, 0o644); err != nil {
		t.Fatalf("write second fixture PRD: %v", err)
	}

	first := sharedCorpusSweep(t, specsRoot, repoRoot)
	second := sharedCorpusSweep(t, specsRoot, repoRoot)
	third := sharedCorpusSweep(t, specsRoot, repoRoot)
	if first != second || first != third {
		t.Fatalf("sweep pointers = %p, %p, %p, want one shared sweep", first, second, third)
	}
	if first.work.specs != 2 || first.work.checkOperations != 2 {
		t.Errorf("sweep work = %#v, want 2 Specs and 2 Check operations", first.work)
	}
	for _, slug := range []string{loopOrderCarrierSlug, secondSlug} {
		if _, ok := first.results[slug]; !ok {
			t.Errorf("sweep results missing Spec %q", slug)
		}
	}
}

func TestCheckLoopOrderRepositoryAgrees(t *testing.T) {
	t.Parallel()

	repoRoot := characterizationRepositoryRoot(t)
	specsRoot := writeLoopOrderCarrier(t, t.TempDir())
	// SC-LOOP-ORDER-DIVERGENT reads the repository's own order statements, so
	// a dedicated carrier keeps the check independent from active and archived
	// repository Specs.
	result, err := speccheck.Check(specsRoot, repoRoot, loopOrderCarrierSlug)
	if err != nil {
		t.Fatalf("Check(repository) error = %v", err)
	}
	if findings := findingsWithCode(result, speccheck.CodeLoopOrderDivergent); len(findings) != 0 {
		t.Fatalf("%s findings = %#v, want corrected repository sources to agree", speccheck.CodeLoopOrderDivergent, findings)
	}
}

func writeLoopOrderFixture(t *testing.T) string {
	t.Helper()

	sourceRoot := characterizationRepositoryRoot(t)
	targetRoot := t.TempDir()
	for _, relative := range []string{
		loopOrderShippedClausePath,
		loopOrderRepositoryGuidePath,
		loopOrderBaselineModulePath,
	} {
		sourcePath := filepath.Join(sourceRoot, filepath.FromSlash(relative))
		content, err := os.ReadFile(sourcePath)
		if err != nil {
			t.Fatalf("read loop-order source %q: %v", sourcePath, err)
		}
		targetPath := filepath.Join(targetRoot, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			t.Fatalf("create loop-order fixture directory: %v", err)
		}
		if err := os.WriteFile(targetPath, content, 0o644); err != nil {
			t.Fatalf("write loop-order fixture %q: %v", targetPath, err)
		}
	}

	writeLoopOrderCarrier(t, targetRoot)
	return targetRoot
}

func TestStageScopeDefaultSweepIsUnchanged(t *testing.T) {
	repoRoot := characterizationRepositoryRoot(t)
	activeRoot := filepath.Join(repoRoot, "docs", "specs")
	assertDefaultStageSweepUnchanged(t, activeRoot, repoRoot)
}

func assertDefaultStageSweepUnchanged(t *testing.T, specsRoot, repoRoot string) {
	t.Helper()

	sweep := sharedCorpusSweep(t, specsRoot, repoRoot)
	for _, slug := range sweep.slugs {
		t.Run(filepath.Base(specsRoot)+"/"+slug, func(t *testing.T) {
			fullResult := sweep.results[slug]
			defaultResult, err := speccheck.CheckStage(specsRoot, repoRoot, slug, speccheck.StageAll)
			if err != nil {
				t.Fatalf("CheckStage(StageAll): %v", err)
			}
			if !reflect.DeepEqual(defaultResult, fullResult) {
				t.Errorf("default stage result = %#v, want unchanged result %#v", defaultResult, fullResult)
			}
		})
	}
}

func checkCorpusSpec(specsRoot, repoRoot, slug string, work *corpusSweepWork) (speccheck.Result, error) {
	if work != nil {
		work.checkOperations++
	}
	return speccheck.Check(specsRoot, repoRoot, slug)
}

var corpusFindingCodes = []string{
	speccheck.CodeDecisionsUnrecorded,
	speccheck.CodeSurfaceRecordUntasked,
	speccheck.CodeSkillVersionUntasked,
	speccheck.CodeVerifyPathUndeclared,
	speccheck.CodeQABytesPinned,
	speccheck.CodeConsumersUnproven,
	speccheck.CodeMigrationConsumersUnnamed,
	speccheck.CodeAbsenceUnproven,
	speccheck.CodeADRAlternativesUnrelated,
	speccheck.CodeCoverageUnread,
	speccheck.CodeSkillsUntasked,
	speccheck.CodeSkillsMalformed,
	speccheck.CodeGlossaryUndeclared,
	speccheck.CodeGlossaryUnplanned,
	speccheck.CodeGlossaryMissing,
	speccheck.CodeTranscriptUndeclared,
	speccheck.CodeTranscriptMalformed,
	speccheck.CodeTranscriptUngated,
	speccheck.CodeCitationUnsupported,
	speccheck.CodeReceiptUnproven,
	speccheck.CodeReceiptMissing,
	speccheck.CodeCLIUndocumented,
	speccheck.CodeConstraintMissing,
	speccheck.CodeConstraintUnreasoned,
	speccheck.CodeConstraintSource,
	speccheck.CodeToolingUnauthorized,
	speccheck.CodeToolingUnbounded,
	speccheck.CodeToolingUndeclared,
	speccheck.CodeADRUnlisted,
	speccheck.CodeADRRelated,
	speccheck.CodeMetricUndeclared,
	speccheck.CodeContractUndeclared,
	speccheck.CodeCoverageUnmapped,
	speccheck.CodeCoverageUntasked,
	speccheck.CodeLoopOrderDivergent,
	speccheck.CodeFindingLifecycle,
	speccheck.CodeRollupMember,
	speccheck.CodeArchiveLicense,
	speccheck.CodeHistoryRetained,
	speccheck.CodeReferenceUnresolved,
	speccheck.CodeVocabularyUndocumented,
	speccheck.CodeVerifyWorkIndependent,
	speccheck.CodeVerifyInvertedExit,
	speccheck.CodeVerifyWrapFragile,
	speccheck.CodeVerifyNonHermetic,
	speccheck.CodeVerifyVacuousCommand,
	speccheck.CodeVerifySelectorUnproven,
	speccheck.CodeRequirementContradictory,
	speccheck.CodeRequirementPathsExclusive,
	speccheck.CodeMeasurementBuildUnnamed,
	speccheck.CodeRehearsalUndeclared,
}

const (
	loopOrderShippedClausePath   = "internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md"
	loopOrderRepositoryGuidePath = "docs/agents/autonomous-work.md"
	loopOrderBaselineModulePath  = "internal/baseline/assets/modules/autonomous-work.json"
	loopOrderCarrierSlug         = "loop-order"
)

func TestCheckLoopOrderDivergent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
	}{
		{
			name: "shipped clause",
			path: loopOrderShippedClausePath,
		},
		{
			name: "repository guide",
			path: loopOrderRepositoryGuidePath,
		},
		{
			name: "Baseline module asset",
			path: loopOrderBaselineModulePath,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repoRoot := writeLoopOrderFixture(t)
			current := readFixtureLoopOrder(t, repoRoot)
			steps := strings.Split(current, ", ")
			if len(steps) < 2 {
				t.Fatalf("shipped loop order has fewer than two steps: %q", current)
			}
			steps[0], steps[len(steps)-1] = strings.TrimPrefix(steps[len(steps)-1], "and "), "and "+steps[0]
			divergent := strings.Join(steps, ", ")
			if divergent == current {
				t.Fatal("loop order mutation did not change the declared order")
			}
			before, err := speccheck.Check(filepath.Join(repoRoot, "docs", "specs"), repoRoot, loopOrderCarrierSlug)
			if err != nil {
				t.Fatalf("Check(unmodified loop-order): %v", err)
			}
			if findings := findingsWithCode(before, speccheck.CodeLoopOrderDivergent); len(findings) != 0 {
				t.Fatalf("unmodified loop order sources already disagree: %#v", findings)
			}
			path := filepath.Join(repoRoot, filepath.FromSlash(tt.path))
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s fixture: %v", tt.name, err)
			}
			if count := strings.Count(string(content), current); count != 1 {
				t.Fatalf("%s fixture contains current order %q %d times, want 1", tt.name, current, count)
			}
			content = []byte(strings.Replace(string(content), current, divergent, 1))
			if err := os.WriteFile(path, content, 0o644); err != nil {
				t.Fatalf("write divergent %s fixture: %v", tt.name, err)
			}

			result, err := speccheck.Check(filepath.Join(repoRoot, "docs", "specs"), repoRoot, loopOrderCarrierSlug)
			if err != nil {
				t.Fatalf("Check(loop-order) error = %v", err)
			}
			finding := requireFinding(t, result, speccheck.CodeLoopOrderDivergent)
			if finding.Severity != speccheck.SeverityError {
				t.Fatalf("severity = %q, want %q", finding.Severity, speccheck.SeverityError)
			}
			for _, sourceLabel := range []string{"shipped clause", "repository guide", "Baseline module asset"} {
				if !strings.Contains(finding.Summary, sourceLabel) {
					t.Errorf("summary = %q, want source %q", finding.Summary, sourceLabel)
				}
			}
			if !strings.Contains(finding.Summary, divergent) {
				t.Errorf("summary = %q, want divergent order %q", finding.Summary, divergent)
			}
			for _, sourcePath := range []string{
				loopOrderShippedClausePath,
				loopOrderRepositoryGuidePath,
				loopOrderBaselineModulePath,
			} {
				if !hasLocation(finding, sourcePath) {
					t.Errorf("locations = %#v, want source %q", finding.Where, sourcePath)
				}
			}
		})
	}
}

func readFixtureLoopOrder(t *testing.T, repoRoot string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(loopOrderShippedClausePath)))
	if err != nil {
		t.Fatalf("read shipped loop order: %v", err)
	}
	const marker = "Follow one order per Spec:"
	if count := strings.Count(string(content), marker); count != 1 {
		t.Fatalf("shipped loop order marker occurs %d times, want 1", count)
	}
	_, remainder, _ := strings.Cut(string(content), marker)
	order, _, found := strings.Cut(remainder, ".")
	order = strings.TrimSpace(order)
	if !found || order == "" {
		t.Fatal("shipped loop order has no complete, non-empty declaration")
	}
	return order
}

func writeLoopOrderCarrier(t *testing.T, root string) string {
	t.Helper()
	specsRoot := filepath.Join(root, "docs", "specs")
	specDir := filepath.Join(specsRoot, loopOrderCarrierSlug)
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("create fixture Spec: %v", err)
	}
	const prd = "---\nspec: " + loopOrderCarrierSlug + "\nstatus: active\n---\n\n# Loop order\n"
	if err := os.WriteFile(filepath.Join(specDir, "_prd.md"), []byte(prd), 0o644); err != nil {
		t.Fatalf("write fixture PRD: %v", err)
	}
	return specsRoot
}

func findingsWithCode(result speccheck.Result, code string) []speccheck.Finding {
	var findings []speccheck.Finding
	for _, finding := range result.Findings {
		if finding.Code == code {
			findings = append(findings, finding)
		}
	}
	return findings
}

func requireFinding(t *testing.T, result speccheck.Result, code string) speccheck.Finding {
	t.Helper()

	for _, finding := range result.Findings {
		if finding.Code == code {
			return finding
		}
	}
	t.Fatalf("Findings = %#v, want code %s", result.Findings, code)
	return speccheck.Finding{}
}

func hasLocation(finding speccheck.Finding, path string) bool {
	for _, location := range finding.Where {
		if location.Path == path && location.Line > 0 {
			return true
		}
	}
	return false
}
