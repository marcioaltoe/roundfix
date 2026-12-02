// Suite: duplicate QA report sections
// Invariant: each repeated body section is named with both source lines.
// Boundary IN: ReportShapeFindings over on-disk reports
// Boundary OUT: import policy, owned by daemon
package speccheck

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportShapeReportsARepeatedSection(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, extra string
		want        bool
	}{
		{"duplicate", "## Findings\nfirst\n## Findings\nsecond\n", true},
		{"backtick example", "## Findings\n````md\n```\n## Findings\n````\n", false},
		{"tilde example", "## Findings\n~~~md\n## Findings\n~~~\n", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			root, path := shapeReportForTest(t, "pass")
			content, err := os.ReadFile(filepath.Join(root, path))
			if err != nil {
				t.Fatal(err)
			}
			first := strings.Count(string(content), "\n") + 1
			content = append(content, []byte(test.extra)...)
			if err := os.WriteFile(filepath.Join(root, path), content, 0o644); err != nil {
				t.Fatal(err)
			}
			findings, err := ReportShapeFindings(root, path)
			if err != nil {
				t.Fatal(err)
			}
			if !test.want {
				if len(findings) != 0 {
					t.Fatalf("fenced heading reported: %+v", findings)
				}
				return
			}
			if len(findings) != 1 || findings[0].Code != CodeMechanicalReportShape || findings[0].Line != first+2 || !strings.Contains(findings[0].Detail, "## Findings") || !strings.Contains(findings[0].Detail, fmt.Sprintf("lines %d and %d", first, first+2)) {
				t.Fatalf("findings = %+v", findings)
			}
		})
	}
}
