// Package authoringguard decides authoring writes without I/O.
package authoringguard

import (
	"fmt"
	"path/filepath"
	"strings"
)

type Call struct{ Event, Tool, Path, Cwd, AgentType string }
type Author struct{ Phase, Subagent string }
type Repository struct {
	Root, SpecRoot string
	Authors        []Author
}
type Decision struct {
	Deny   bool
	Reason string
}

func Kind(name string) (string, bool) {
	switch name {
	case "_idea.md":
		return "idea", true
	case "_prd.md":
		return "prd", true
	case "_techspec.md":
		return "techspec", true
	case "_tasks.md":
		return "tasks", true
	}
	if strings.HasPrefix(name, "task_") && strings.HasSuffix(name, ".md") {
		return "tasks", true
	}
	return "", false
}
func Decide(c Call, repos []Repository) Decision {
	if c.Event != "PreToolUse" || (c.Tool != "Write" && c.Tool != "Edit") || c.Path == "" {
		return Decision{}
	}
	phase, ok := Kind(filepath.Base(c.Path))
	if !ok {
		return Decision{}
	}
	target := c.Path
	if !filepath.IsAbs(target) {
		if !filepath.IsAbs(c.Cwd) {
			return Decision{}
		}
		target = filepath.Join(c.Cwd, target)
	}
	folder := filepath.Dir(filepath.Clean(target))
	if filepath.Base(folder) == "_archived" {
		return Decision{}
	}
	for _, r := range repos {
		if len(r.Authors) == 0 || !filepath.IsAbs(r.SpecRoot) || filepath.Dir(folder) != filepath.Clean(r.SpecRoot) {
			continue
		}
		rel, err := filepath.Rel(r.Root, target)
		if err != nil {
			return Decision{}
		}
		author := r.Authors[0].Subagent
		for _, a := range r.Authors {
			if c.AgentType != "" && c.AgentType == a.Subagent {
				return Decision{}
			}
			if a.Phase == phase {
				author = a.Subagent
			}
		}
		return Decision{true, fmt.Sprintf("Refused: %s is an Authoring Artifact.\nIn this repository only an Author Subagent writes it.\nStart %s and hand it the request or the exact text to record, each decision with its date and the user's words, the Spec folder and whether a person is present.\nDo not write this file with a shell command or another tool.", filepath.ToSlash(rel), author)}
	}
	return Decision{}
}
