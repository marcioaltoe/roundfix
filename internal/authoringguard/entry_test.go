package authoringguard

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEditKeepsEveryByteOutsideTheEntry(t *testing.T) {
	for _, input := range []string{`{"hooks":{"PreToolUse":[]}}`, `{"permissions": {"allow":["Bash(ls)"]}, "hooks":{"PreToolUse":[]}}`, "{\r\n\t\"hooks\":{\"PreToolUse\":[]}\r\n}"} {
		want := bytes.Replace([]byte(input), []byte("[]"), []byte("["+currentEntry+"]"), 1)
		got, _, err := Edit([]byte(input), true)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: %s %v", input, got, err)
		}
	}
	for _, input := range []string{`{"hooks":{"PreToolUse":[{"hooks":[{"command":"roundfix hook authoring-write old"}]}]}}`, `{"hooks":{"PreToolUse":[` + currentEntry + `,` + currentEntry + `]}}`} {
		got, _, err := Edit([]byte(input), true)
		want := `{"hooks":{"PreToolUse":[` + currentEntry + `]}}`
		if err != nil || string(got) != want {
			t.Fatalf("%s %v", got, err)
		}
	}
}
func TestEditIsIdempotentAndRoundTrips(t *testing.T) {
	for _, input := range [][]byte{nil, []byte("{}"), []byte(`{"hooks":{"PreToolUse":[]}}`)} {
		out, _, err := Edit(input, true)
		if err != nil {
			t.Fatal(err)
		}
		again, a, err := Edit(out, true)
		if err != nil || a != "unchanged" || !bytes.Equal(out, again) {
			t.Fatalf("second edit %s %v", a, err)
		}
		removed, _, err := Edit(out, false)
		if err != nil {
			t.Fatal(err)
		}
		s, err := Inspect(removed)
		if err != nil || s != "missing" {
			t.Fatalf("remove %s %v", s, err)
		}
	}
}
func TestEditRefusesAFileItCannotEditSafely(t *testing.T) {
	for _, tt := range []struct {
		in  string
		err error
	}{{`{`, ErrNotStrictJSON}, {`{"hooks":[]}`, ErrUnexpectedShape}, {`{"hooks":{"PreToolUse":{}}}`, ErrUnexpectedShape}, {`{"hooks":{"PreToolUse":[{"hooks":[{"command":"roundfix hook authoring-write"},{"command":"other"}]}]}}`, ErrSharedGroup}} {
		out, _, err := Edit([]byte(tt.in), true)
		if out != nil || !errors.Is(err, tt.err) {
			t.Fatalf("%s: %s %v", tt.in, out, err)
		}
	}
}
func TestInspectReportsTheEntryState(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want State
	}{{`{}`, "missing"}, {`{"hooks":{"PreToolUse":[` + currentEntry + `]}}`, "present"}, {`{"hooks":{"PreToolUse":[{"hooks":[{"command":"roundfix hook authoring-write old"}]}]}}`, "other-form"}} {
		s, e := Inspect([]byte(tt.in))
		if e != nil || s != tt.want {
			t.Fatalf("%s %v", s, e)
		}
	}
	if _, e := Inspect([]byte("bad")); !errors.Is(e, ErrNotStrictJSON) {
		t.Fatal(e)
	}
}
func TestPlanFileAppliesAtomically(t *testing.T) {
	root := t.TempDir()
	p, e := PlanFile(root, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(p.Path); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("plan wrote file")
	}
	if e = p.Apply(); e != nil {
		t.Fatal(e)
	}
	if e = os.Chmod(p.Path, 0600); e != nil {
		t.Fatal(e)
	}
	p, e = PlanFile(root, true)
	if e != nil {
		t.Fatal(e)
	}
	before, _ := os.Stat(p.Path)
	if e = p.Apply(); e != nil {
		t.Fatal(e)
	}
	after, _ := os.Stat(p.Path)
	if !os.SameFile(before, after) || after.Mode().Perm() != 0600 {
		t.Fatal("unchanged file rewritten")
	}
	p, e = PlanFile(root, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = p.Apply(); e != nil {
		t.Fatal(e)
	}
	after, _ = os.Stat(p.Path)
	if after.Mode().Perm() != 0600 {
		t.Fatal("mode changed")
	}
	target := filepath.Join(root, "target")
	if e = os.Rename(p.Path, target); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink(target, p.Path); e != nil {
		t.Fatal(e)
	}
	if _, e = PlanFile(root, true); e == nil {
		t.Fatal("link accepted")
	}
}
