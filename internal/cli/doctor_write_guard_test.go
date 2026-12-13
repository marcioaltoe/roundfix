package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"roundfix/internal/authoringguard"
	"strings"
	"testing"
)

func TestDoctorReportsTheAuthoringWriteGuard(t *testing.T) {
	t.Parallel()
	present, _, err := authoringguard.Edit([]byte("{}"), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, data, line string }{
		{"present", string(present), "ok (.claude/settings.json holds the entry; it needs Claude Code 2.1.69 or newer)"},
		{"missing", "{}", "warn (.claude/settings.json lacks the Authoring Write Guard entry; next: roundfix skills install --target project)"},
		{"other", strings.Replace(string(present), "Write|Edit", "Write", 1), "warn (.claude/settings.json holds another form of the Authoring Write Guard entry; next: roundfix skills install --target project)"},
		{"invalid", "{", "warn (.claude/settings.json cannot be read as strict JSON; next: fix the file, then run roundfix skills install --target project)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, root := withCLIWorkspace(t)
			writeAuthoringCommandFile(t, root, ".roundfixrc.yml", "skills:\n  authoring:\n    claude:\n      prd: {model: opus}\n")
			writeAuthoringCommandFile(t, root, ".claude/settings.json", tc.data)
			configureAuthoringDoctorFixture(t)
			var out, diagnostic bytes.Buffer
			code := runCLI(t, []string{"doctor"}, &out, &diagnostic)
			if code != 0 || diagnostic.Len() != 0 {
				t.Fatalf("exit=%d stderr=%s", code, &diagnostic)
			}
			if !strings.Contains(out.String(), "authoring-write-guard: "+tc.line+"\n") {
				t.Fatal(out.String())
			}
			models := strings.Index(out.String(), "authoring-models:")
			guard := strings.Index(out.String(), "authoring-write-guard:")
			compact := strings.Index(out.String(), "claude-auto-compact:")
			if models < 0 || guard <= models || compact <= guard {
				t.Fatal(out.String())
			}
			after, err := os.ReadFile(filepath.Join(root, ".claude/settings.json"))
			if err != nil || string(after) != tc.data {
				t.Fatalf("settings changed: %s, %v", after, err)
			}
		})
	}
}

func TestDoctorOmitsTheAuthoringWriteGuardWithoutADeclaration(t *testing.T) {
	t.Parallel()
	for _, declaration := range []string{"{}", "skills:\n  authoring:\n    claude:\n      research: {model: sonnet}\n"} {
		t.Run(declaration, func(t *testing.T) {
			t.Parallel()
			_, root := withCLIWorkspace(t)
			writeAuthoringCommandFile(t, root, ".roundfixrc.yml", declaration)
			configureAuthoringDoctorFixture(t)
			var out, diagnostic bytes.Buffer
			if code := runCLI(t, []string{"doctor"}, &out, &diagnostic); code != 0 || diagnostic.Len() != 0 {
				t.Fatalf("exit=%d stderr=%s", code, &diagnostic)
			}
			if strings.Contains(out.String(), "authoring-write-guard:") {
				t.Fatal(out.String())
			}
		})
	}
}

func TestDoctorConfinesGuardInspection(t *testing.T) {
	t.Parallel()
	for _, parent := range []bool{false, true} {
		t.Run(fmt.Sprint(parent), func(t *testing.T) {
			_, root := withCLIWorkspace(t)
			writeAuthoringCommandFile(t, root, ".roundfixrc.yml", authoringCommandFixture)
			outside := t.TempDir()
			data, _, err := authoringguard.Edit([]byte("{}"), true)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(outside, "settings.json"), data, 0600); err != nil {
				t.Fatal(err)
			}
			target, link := outside, filepath.Join(root, ".claude")
			if !parent {
				if err := os.Mkdir(link, 0755); err != nil {
					t.Fatal(err)
				}
				target = filepath.Join(outside, "settings.json")
				link = filepath.Join(link, "settings.json")
			}
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			configureAuthoringDoctorFixture(t)
			var out, diagnostic bytes.Buffer
			if code := runCLI(t, []string{"doctor"}, &out, &diagnostic); code != 0 || diagnostic.Len() != 0 {
				t.Fatalf("%d %s", code, &diagnostic)
			}
			if !strings.Contains(out.String(), "authoring-write-guard: warn (.claude/settings.json cannot be read as strict JSON;") {
				t.Fatal(&out)
			}
			after, err := os.ReadFile(filepath.Join(outside, "settings.json"))
			if err != nil || !bytes.Equal(after, data) {
				t.Fatal("Doctor changed settings", err)
			}
		})
	}
}
