package authoringguard

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	for n, input := range [][]byte{nil, []byte("{}"), []byte(`{"hooks":{"PreToolUse":[]}}`)} {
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
		want := []string{"{\n  \"hooks\": {\n    \"PreToolUse\": []\n  }\n}\n", `{"hooks": {"PreToolUse": []}}`, `{"hooks":{"PreToolUse":[]}}`}[n]
		if string(removed) != want {
			t.Fatalf("removed bytes %q want %q", removed, want)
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

func TestGuardSettingsRejectStalePlans(t *testing.T) {
	for _, change := range []string{"create", "remove", "replace", "mode", "content"} {
		t.Run(change, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, ".claude/settings.json")
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if change != "create" {
				if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			p, err := PlanFile(root, true)
			if err != nil {
				t.Fatal(err)
			}
			switch change {
			case "create":
				err = os.WriteFile(path, []byte("{}"), 0600)
			case "remove":
				err = os.Remove(path)
			case "replace":
				err = os.Rename(path, path+".old")
				if err == nil {
					err = os.WriteFile(path, []byte("{}"), 0600)
				}
			case "mode":
				err = os.Chmod(path, 0644)
			case "content":
				err = os.WriteFile(path, []byte("{\"other\":true}"), 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			before, _ := os.ReadFile(path)
			info, _ := os.Stat(path)
			if err = p.Apply(); err == nil {
				t.Fatal("stale plan accepted")
			}
			after, _ := os.ReadFile(path)
			next, _ := os.Stat(path)
			if !bytes.Equal(before, after) || (info == nil) != (next == nil) || info != nil && (!os.SameFile(info, next) || info.Mode() != next.Mode()) {
				t.Fatal("newer state changed")
			}
			fresh, err := PlanFile(root, true)
			if err != nil {
				t.Fatal(err)
			}
			if err = fresh.Apply(); err != nil {
				t.Fatal(err)
			}
			matches, _ := filepath.Glob(filepath.Join(root, ".claude/.settings-*"))
			if len(matches) != 0 {
				t.Fatal(matches)
			}
		})
	}
}

func TestGuardSettingsStayWithinTheProject(t *testing.T) {
	for _, declared := range []bool{false, true} {
		for _, component := range []string{"parent", "leaf"} {
			t.Run(component+fmt.Sprint(declared), func(t *testing.T) {
				root := t.TempDir()
				other := t.TempDir()
				path := filepath.Join(root, ".claude")
				if component == "leaf" {
					if err := os.Mkdir(path, 0755); err != nil {
						t.Fatal(err)
					}
					path = filepath.Join(path, "settings.json")
					other = filepath.Join(other, "settings.json")
					if err := os.WriteFile(other, []byte("{}"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.Symlink(other, path); err != nil {
					t.Fatal(err)
				}
				if _, err := PlanFile(root, declared); err == nil {
					t.Fatal("link accepted")
				}
			})
		}
	}
}

func TestGuardEntryUsesLocalIndentation(t *testing.T) {
	cases := []struct{ name, input, added, removed string }{
		{"split_root", "{\n  \"other\":\n      1\n}\n", "{\n  \"other\":\n      1,\n  \"hooks\": {\n    \"PreToolUse\": [" + currentEntry + "]\n  }\n}\n", "{\n  \"other\":\n      1,\n  \"hooks\": {\n    \"PreToolUse\": []\n  }\n}\n"},
		{"split_nested", "{\n  \"hooks\": {\n    \"Stop\":\n        []\n  }\n}", "{\n  \"hooks\": {\n    \"Stop\":\n        [],\n    \"PreToolUse\": [" + currentEntry + "]\n  }\n}", "{\n  \"hooks\": {\n    \"Stop\":\n        [],\n    \"PreToolUse\": []\n  }\n}"},
		{"compact", "{}", `{"hooks": {"PreToolUse": [` + currentEntry + `]}}`, `{"hooks": {"PreToolUse": []}}`},
		{"tabs", "{\n\t\"other\": 1\n}", "{\n\t\"other\": 1,\n\t\"hooks\": {\n\t\t\"PreToolUse\": [" + currentEntry + "]\n\t}\n}", "{\n\t\"other\": 1,\n\t\"hooks\": {\n\t\t\"PreToolUse\": []\n\t}\n}"},
		{"four", "{\n    \"other\": 1\n}\n", "{\n    \"other\": 1,\n    \"hooks\": {\n        \"PreToolUse\": [" + currentEntry + "]\n    }\n}\n", "{\n    \"other\": 1,\n    \"hooks\": {\n        \"PreToolUse\": []\n    }\n}\n"},
		{"mixed", "{\n  \"hooks\": {\n      \"Stop\": []\n  }\n}", "{\n  \"hooks\": {\n      \"Stop\": [],\n      \"PreToolUse\": [" + currentEntry + "]\n  }\n}", "{\n  \"hooks\": {\n      \"Stop\": [],\n      \"PreToolUse\": []\n  }\n}"},
		{"compact-nested", `{"hooks":{"Stop":[]}}`, `{"hooks":{"Stop":[],"PreToolUse": [` + currentEntry + `]}}`, `{"hooks":{"Stop":[],"PreToolUse": []}}`},
		{"crlf", "{\r\n\t\"hooks\": {\r\n\t\t\"Stop\": []\r\n\t}\r\n}\r\n", "{\r\n\t\"hooks\": {\r\n\t\t\"Stop\": [],\r\n\t\t\"PreToolUse\": [" + currentEntry + "]\r\n\t}\r\n}\r\n", "{\r\n\t\"hooks\": {\r\n\t\t\"Stop\": [],\r\n\t\t\"PreToolUse\": []\r\n\t}\r\n}\r\n"},
		{"empty-array", `{"hooks":{"PreToolUse":[]}}`, `{"hooks":{"PreToolUse":[` + currentEntry + `]}}`, `{"hooks":{"PreToolUse":[]}}`},
		{"populated-array", `{"hooks":{"PreToolUse":[{"matcher":"Read","hooks":[]}]}}`, `{"hooks":{"PreToolUse":[{"matcher":"Read","hooks":[]}, ` + currentEntry + `]}}`, `{"hooks":{"PreToolUse":[{"matcher":"Read","hooks":[]}]}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := Edit([]byte(tc.input), true)
			if err != nil || string(got) != tc.added {
				t.Fatalf("add %q want %q: %v", got, tc.added, err)
			}
			again, _, err := Edit(got, true)
			if err != nil || string(again) != tc.added {
				t.Fatalf("reinstall %q: %v", again, err)
			}
			old := bytes.Replace(got, []byte("Write|Edit"), []byte("Write"), 1)
			replacement, _, err := Edit(old, true)
			if err != nil || string(replacement) != tc.added {
				t.Fatalf("replace %q: %v", replacement, err)
			}
			removed, _, err := Edit(got, false)
			if err != nil || string(removed) != tc.removed {
				t.Fatalf("remove %q want %q: %v", removed, tc.removed, err)
			}
		})
	}
}

func TestGuardSettingsRevalidateUndeclaredAndNoOpPlans(t *testing.T) {
	for _, declared := range []bool{false, true} {
		for _, change := range []string{"parent-link", "parent-replaced", "leaf-directory", "leaf-link", "mode", "content", "same-bytes"} {
			t.Run(fmt.Sprint(declared)+change, func(t *testing.T) {
				root := t.TempDir()
				p, err := PlanFile(root, true)
				if err != nil {
					t.Fatal(err)
				}
				if err = p.Apply(); err != nil {
					t.Fatal(err)
				}
				p, err = PlanFile(root, declared)
				if err != nil {
					t.Fatal(err)
				}
				original, err := os.ReadFile(p.Path)
				if err != nil {
					t.Fatal(err)
				}
				switch change {
				case "parent-link":
					if err = os.Rename(filepath.Dir(p.Path), filepath.Join(root, "saved")); err != nil {
						t.Fatal(err)
					}
					err = os.Symlink(filepath.Join(root, "saved"), filepath.Dir(p.Path))
				case "parent-replaced":
					if err = os.Rename(filepath.Dir(p.Path), filepath.Join(root, "saved")); err != nil {
						t.Fatal(err)
					}
					if err = os.Mkdir(filepath.Dir(p.Path), 0755); err != nil {
						t.Fatal(err)
					}
					err = os.WriteFile(p.Path, original, 0644)
				case "leaf-directory", "leaf-link", "same-bytes":
					if err = os.Rename(p.Path, p.Path+".saved"); err != nil {
						t.Fatal(err)
					}
					if change == "leaf-directory" {
						err = os.Mkdir(p.Path, 0755)
					} else if change == "leaf-link" {
						err = os.Symlink(p.Path+".saved", p.Path)
					} else {
						err = os.WriteFile(p.Path, original, 0644)
					}
				case "mode":
					err = os.Chmod(p.Path, 0600)
				case "content":
					err = os.WriteFile(p.Path, append(original, ' '), 0644)
				}
				if err != nil {
					t.Fatal(err)
				}
				before, _ := os.Lstat(p.Path)
				data, _ := os.ReadFile(p.Path)
				if err = p.Apply(); err == nil {
					t.Fatal("changed state accepted")
				}
				after, _ := os.Lstat(p.Path)
				got, _ := os.ReadFile(p.Path)
				if !os.SameFile(before, after) || before.Mode() != after.Mode() || !bytes.Equal(data, got) {
					t.Fatal("refusal mutated state")
				}
				entries, err := os.ReadDir(filepath.Dir(p.Path))
				if err != nil {
					t.Fatal(err)
				}
				for _, entry := range entries {
					if strings.HasPrefix(entry.Name(), ".settings-") {
						t.Fatal("temporary residue")
					}
				}
			})
		}
	}
}

func TestGuardSettingsRejectNonRegularPaths(t *testing.T) {
	for _, declared := range []bool{false, true} {
		for _, parent := range []bool{false, true} {
			t.Run(fmt.Sprint(declared, parent), func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, ".claude")
				if parent {
					if err := os.WriteFile(path, []byte("inert"), 0600); err != nil {
						t.Fatal(err)
					}
				} else {
					if err := os.MkdirAll(filepath.Join(path, "settings.json"), 0755); err != nil {
						t.Fatal(err)
					}
				}
				if _, err := PlanFile(root, declared); err == nil {
					t.Fatal("nonregular path accepted")
				}
				if _, err := ReadSettings(root); err == nil {
					t.Fatal("Doctor accepted nonregular path")
				}
			})
		}
	}
}
