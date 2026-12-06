package spec

import (
	"reflect"
	"testing"
)

func TestDecisionsNeededReadsOnlyTheResultSection(t *testing.T) {
	t.Parallel()
	content := "## Requirements\nDecision needed: Outside?\n## Result\nDecision needed: First?  \n- Decision needed: Second?\nDecision needed:  \n## Follow-up\nDecision needed: Outside again?\n"
	want := []string{"First?", "Second?"}
	if got := DecisionsNeeded(content); !reflect.DeepEqual(got, want) {
		t.Fatalf("questions = %q, want %q", got, want)
	}
	for _, marker := range []string{"-", "*", "+"} {
		if got := DecisionsNeeded("## Result\n  " + marker + "  Decision needed: Question?\n"); !reflect.DeepEqual(got, []string{"Question?"}) {
			t.Errorf("marker %s: %q", marker, got)
		}
	}
}
