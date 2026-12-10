package config

import (
	"fmt"
	"strings"
)

// RecommendedAutoCompactWindow is the recommended maximum Claude token window.
const RecommendedAutoCompactWindow = 300000

var recommendedAuthoringDeclaration = AuthoringHarness{
	Reader:   &AuthoringEntry{Model: "haiku", ReasoningEffort: "low"},
	Idea:     &AuthoringEntry{Model: "fable", ReasoningEffort: "high", Fallback: &AuthoringFallback{Model: "opus", ReasoningEffort: "high"}},
	PRD:      &AuthoringEntry{Model: "fable", ReasoningEffort: "high", Fallback: &AuthoringFallback{Model: "opus", ReasoningEffort: "high"}},
	TechSpec: &AuthoringEntry{Model: "fable", ReasoningEffort: "high", Fallback: &AuthoringFallback{Model: "opus", ReasoningEffort: "high"}},
	Tasks:    &AuthoringEntry{Model: "opus", ReasoningEffort: "high", Fallback: &AuthoringFallback{Model: "sonnet", ReasoningEffort: "high"}},
	Research: &ResearchEntry{AuthoringEntry: AuthoringEntry{Model: "sonnet", ReasoningEffort: "medium"}, Tools: []string{"WebSearch", "WebFetch"}},
}

// RecommendedAuthoringDeclaration returns a fresh copy of the Recommended
// Authoring Declaration for the claude harness, including the research tools
// WebSearch and WebFetch.
func RecommendedAuthoringDeclaration() AuthoringHarness {
	idea, prd := *recommendedAuthoringDeclaration.Idea, *recommendedAuthoringDeclaration.PRD
	techspec, tasks := *recommendedAuthoringDeclaration.TechSpec, *recommendedAuthoringDeclaration.Tasks
	reader := *recommendedAuthoringDeclaration.Reader
	research := *recommendedAuthoringDeclaration.Research
	research.Tools = append([]string{}, research.Tools...)
	for _, entry := range []*AuthoringEntry{&idea, &prd, &techspec, &tasks} {
		fallback := *entry.Fallback
		entry.Fallback = &fallback
	}
	return AuthoringHarness{Idea: &idea, PRD: &prd, TechSpec: &techspec, Tasks: &tasks, Research: &research, Reader: &reader}
}

// RecommendedAuthoringYAML renders the declaration for .roundfixrc.yml,
// starting at skills: and ending with a newline, with WebSearch and WebFetch
// under research.tools.
func RecommendedAuthoringYAML() string {
	declaration := RecommendedAuthoringDeclaration()
	var block strings.Builder
	block.WriteString("skills:\n  authoring:\n    claude:\n")
	for _, phase := range []struct {
		key   string
		entry *AuthoringEntry
	}{
		{"idea", declaration.Idea},
		{"prd", declaration.PRD},
		{"techspec", declaration.TechSpec},
		{"tasks", declaration.Tasks},
		{"research", &declaration.Research.AuthoringEntry},
		{"reader", declaration.Reader},
	} {
		fmt.Fprintf(&block, "      %s:\n        model: %s\n        reasoning_effort: %s\n", phase.key, phase.entry.Model, phase.entry.ReasoningEffort)
		if phase.key == "research" {
			fmt.Fprintf(&block, "        tools: [%s]\n", strings.Join(declaration.Research.Tools, ", "))
		}
		if fallback := phase.entry.Fallback; fallback != nil {
			fmt.Fprintf(&block, "        fallback:\n          model: %s\n          reasoning_effort: %s\n", fallback.Model, fallback.ReasoningEffort)
		}
	}
	return block.String()
}

// AuthoringDifference names one declared field that differs from the recommendation.
type AuthoringDifference struct {
	Phase       string
	Field       string
	Declared    string
	Recommended string
}

// AuthoringDeclarationDifferences compares authoring selections in phase and field order.
// Research tools and reader selections are deliberately outside this comparison.
func AuthoringDeclarationDifferences(declared AuthoringHarness) []AuthoringDifference {
	recommended := RecommendedAuthoringDeclaration()
	var differences []AuthoringDifference
	var research *AuthoringEntry
	if declared.Research != nil {
		research = &declared.Research.AuthoringEntry
	}
	for _, phase := range []struct {
		name                  string
		declared, recommended *AuthoringEntry
	}{
		{"idea", declared.Idea, recommended.Idea}, {"prd", declared.PRD, recommended.PRD},
		{"techspec", declared.TechSpec, recommended.TechSpec}, {"tasks", declared.Tasks, recommended.Tasks},
		{"research", research, &recommended.Research.AuthoringEntry},
	} {
		add := func(field, value, want string) {
			differences = append(differences, AuthoringDifference{phase.name, field, value, want})
		}
		entry, want := phase.declared, phase.recommended
		if entry == nil {
			add("", "", want.Model+"/"+want.ReasoningEffort)
			continue
		}
		if !strings.EqualFold(entry.Model, want.Model) {
			add("model", entry.Model, want.Model)
		}
		if entry.ReasoningEffort != want.ReasoningEffort {
			add("reasoning_effort", entry.ReasoningEffort, want.ReasoningEffort)
		}
		if phase.name == "research" {
			continue
		}
		fallbackValue := func(f *AuthoringFallback) string {
			if f == nil {
				return ""
			}
			return f.Model + "/" + f.ReasoningEffort
		}
		gotFallback, wantFallback := fallbackValue(entry.Fallback), fallbackValue(want.Fallback)
		equal := entry.Fallback == nil && want.Fallback == nil
		if entry.Fallback != nil && want.Fallback != nil {
			equal = strings.EqualFold(entry.Fallback.Model, want.Fallback.Model) && entry.Fallback.ReasoningEffort == want.Fallback.ReasoningEffort
		}
		if !equal {
			if wantFallback == "" {
				wantFallback = "none"
			}
			add("fallback", gotFallback, wantFallback)
		}
	}
	return differences
}
