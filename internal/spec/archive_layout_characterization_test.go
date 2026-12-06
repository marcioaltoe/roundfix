package spec

// Suite: archive layout characterization through Spec 0094 Task 02
// Invariant: each retired-artifact path, its single owner, the conditional
// Secondbrain clause, and the deliberately re-recorded corpus golden remain
// explicit while the Spec moves each contract in its assigned Task.
// Boundary IN: repository documentation directories and the docscontract corpus golden.
// Boundary OUT: retirement classification, fleet relocation, and documentation
// carriers assigned to other Tasks.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type retiredFamilyLocation struct {
	family              string
	kind                ArchiveKind
	directory           string
	presentInRepository bool
}

var archiveLayoutAfterSpec0094Task02 = []retiredFamilyLocation{
	{family: "Specs", kind: ArchiveKindSpec, directory: "docs/history/specs", presentInRepository: true},
	{family: "findings", kind: ArchiveKindFinding, directory: "docs/history/findings"},
	{family: "ADRs", kind: ArchiveKindADR, directory: "docs/history/adr"},
	{family: "backlog entries", kind: ArchiveKindBacklog, directory: "docs/history/backlog"},
	{family: "Review Artifacts", kind: ArchiveKindReview, directory: "docs/history/reviews"},
}

func TestArchiveLayoutCharacterizationRecordsEveryRetiredFamily(t *testing.T) {
	t.Parallel()

	want := []retiredFamilyLocation{
		{family: "Specs", kind: ArchiveKindSpec, directory: "docs/history/specs", presentInRepository: true},
		{family: "findings", kind: ArchiveKindFinding, directory: "docs/history/findings"},
		{family: "ADRs", kind: ArchiveKindADR, directory: "docs/history/adr"},
		{family: "backlog entries", kind: ArchiveKindBacklog, directory: "docs/history/backlog"},
		{family: "Review Artifacts", kind: ArchiveKindReview, directory: "docs/history/reviews"},
	}
	if !reflect.DeepEqual(archiveLayoutAfterSpec0094Task02, want) {
		t.Fatalf("archive layout characterization = %#v, want %#v", archiveLayoutAfterSpec0094Task02, want)
	}

	repositoryRoot := archiveLayoutCharacterizationRepositoryRoot(t)
	for _, retiredFamily := range archiveLayoutAfterSpec0094Task02 {
		t.Run(retiredFamily.family, func(t *testing.T) {
			t.Parallel()

			if got := ArchiveDir(retiredFamily.kind); got != retiredFamily.directory {
				t.Fatalf("ArchiveDir(%q) = %q, want %q", retiredFamily.kind, got, retiredFamily.directory)
			}
			if !retiredFamily.presentInRepository {
				return
			}
			info, err := os.Stat(filepath.Join(repositoryRoot, filepath.FromSlash(retiredFamily.directory)))
			if retiredFamily.kind == ArchiveKindSpec && errors.Is(err, os.ErrNotExist) {
				return
			}
			if err != nil {
				t.Fatalf("stat current %s directory %q: %v", retiredFamily.family, retiredFamily.directory, err)
			}
			if !info.IsDir() {
				t.Fatalf("current %s location %q is not a directory", retiredFamily.family, retiredFamily.directory)
			}
		})
	}
}

type archiveLayoutCorpusGolden struct {
	Schema string         `json:"schema"`
	Update string         `json:"update"`
	Active map[string]int `json:"active"`
}

func TestArchiveLayoutCharacterizationPinsCorpusGoldenAfterSpec0095(t *testing.T) {
	t.Parallel()

	repositoryRoot := archiveLayoutCharacterizationRepositoryRoot(t)
	path := filepath.Join(repositoryRoot, "internal", "docscontract", "testdata", "corpus-golden.json")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read corpus golden %q: %v", path, err)
	}
	var got archiveLayoutCorpusGolden
	decoder := json.NewDecoder(strings.NewReader(string(content)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&got); err != nil {
		t.Fatalf("parse corpus golden %q: %v", path, err)
	}

	want := archiveLayoutCorpusGolden{
		Schema: "roundfix-speccheck-corpus/v2",
		Update: "Re-recorded because retiring Specs 0126 and 0127 as superseded left no portfolio Spec in the active corpus. The active corpus reports no findings for SC-METRIC-UNDECLARED or SC-CONTRACT-UNDECLARED and no errors from either detector. SC-VERIFY-WRAP-FRAGILE joined the characterized code set at 0. After an intentional detector change, run the focused corpus test, inspect its actual active counts, and update this file and the characterization that pins it in the same change. Spec 0191 Task 01 adds proved Claim Receipts and the contract horizon; SC-RECEIPT-UNPROVEN and SC-RECEIPT-MISSING join the characterized code set at 0, with every earlier count unchanged. Spec 0191 Task 02 adds declared, well-formed and traced Surface Transcripts; SC-TRANSCRIPT-UNDECLARED, SC-TRANSCRIPT-MALFORMED and SC-TRANSCRIPT-UNGATED join at 0, with every earlier count unchanged. SC-GLOSSARY-UNDECLARED, SC-GLOSSARY-UNPLANNED and SC-GLOSSARY-MISSING join the characterized code set at 0. SC-SKILLS-UNTASKED and SC-SKILLS-MALFORMED join the characterized code set at 0, with every earlier count unchanged. SC-ABSENCE-UNPROVEN, SC-ADR-ALTERNATIVES-UNRELATED and SC-COVERAGE-UNREAD join the characterized code set at 0, with every earlier count unchanged. SC-CONSUMERS-UNPROVEN joins the characterized code set at 0, with every earlier count unchanged. SC-QA-BYTES-PINNED joins the characterized code set at 0, with every earlier count unchanged. SC-HISTORY-RETAINED joins at 0, gated on the recorded retirement rule. SC-SURFACE-RECORD-UNTASKED joins the characterized code set, with every earlier count unchanged. SC-DECISIONS-UNRECORDED joins the characterized code set, with every earlier count unchanged. SC-SKILL-VERSION-UNTASKED joins the characterized code set, with every earlier count unchanged. SC-VERIFY-PATH-UNDECLARED joins the characterized code set, with every earlier count unchanged. SC-VERIFY-SELECTOR-UNPROVEN joins the characterized code set at 0. SC-REQUIREMENT-PATHS-EXCLUSIVE and SC-MEASUREMENT-BUILD-UNNAMED join the characterized code set at 0. SC-MIGRATION-CONSUMERS-UNNAMED joins the characterized code set at 0.",
		Active: map[string]int{
			"SC-REQUIREMENT-PATHS-EXCLUSIVE": 0,
			"SC-MEASUREMENT-BUILD-UNNAMED":   0,

			"SC-VERIFY-PATH-UNDECLARED":      0,
			"SC-SKILL-VERSION-UNTASKED":      0,
			"SC-DECISIONS-UNRECORDED":        0,
			"SC-SURFACE-RECORD-UNTASKED":     0,
			"SC-QA-BYTES-PINNED":             0,
			"SC-CONSUMERS-UNPROVEN":          0,
			"SC-MIGRATION-CONSUMERS-UNNAMED": 0,
			"SC-ABSENCE-UNPROVEN":            0,
			"SC-ADR-ALTERNATIVES-UNRELATED":  0,
			"SC-COVERAGE-UNREAD":             0,
			"SC-SKILLS-UNTASKED":             0,
			"SC-SKILLS-MALFORMED":            0,
			"SC-GLOSSARY-UNDECLARED":         0,
			"SC-GLOSSARY-UNPLANNED":          0,
			"SC-GLOSSARY-MISSING":            0,
			"SC-ADR-RELATED":                 0,
			"SC-ADR-UNLISTED":                0,
			"SC-ARCHIVE-LICENSE":             0,
			"SC-HISTORY-RETAINED":            0,
			"SC-CITATION-UNSUPPORTED":        0,
			"SC-CLI-UNDOCUMENTED":            0,
			"SC-CONSTRAINT-MISSING":          0,
			"SC-CONSTRAINT-SOURCE":           0,
			"SC-CONSTRAINT-UNREASONED":       0,
			"SC-CONTRACT-UNDECLARED":         0,
			"SC-COVERAGE-UNMAPPED":           0,
			"SC-COVERAGE-UNTASKED":           0,
			"SC-FINDING-LIFECYCLE":           0,
			"SC-LOOP-ORDER-DIVERGENT":        0,
			"SC-METRIC-UNDECLARED":           0,
			"SC-RECEIPT-UNPROVEN":            0,
			"SC-TRANSCRIPT-UNDECLARED":       0,
			"SC-TRANSCRIPT-MALFORMED":        0,
			"SC-TRANSCRIPT-UNGATED":          0,
			"SC-RECEIPT-MISSING":             0,
			"SC-REF-UNRESOLVED":              0,
			"SC-REHEARSAL-UNDECLARED":        0,
			"SC-REQUIREMENT-CONTRADICTORY":   0,
			"SC-ROLLUP-MEMBER":               0,
			"SC-TOOLING-UNAUTHORIZED":        0,
			"SC-TOOLING-UNBOUNDED":           0,
			"SC-TOOLING-UNDECLARED":          0,
			"SC-VERIFY-INVERTED-EXIT":        0,
			"SC-VERIFY-NON-HERMETIC":         0,
			"SC-VERIFY-SELECTOR-UNPROVEN":    0,
			"SC-VERIFY-VACUOUS-COMMAND":      0,
			"SC-VERIFY-WRAP-FRAGILE":         0,
			"SC-VERIFY-WORK-INDEPENDENT":     0,
			"SC-VOCABULARY-UNDOCUMENTED":     0,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("corpus golden after Spec 0095 = %#v, want %#v", got, want)
	}
}

func archiveLayoutCharacterizationRepositoryRoot(t *testing.T) string {
	t.Helper()

	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller could not locate the repository")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(testFile), "..", ".."))
}
