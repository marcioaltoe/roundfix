package baseline

import (
	"slices"
	"strings"
	"testing"
)

var cutSkillNames = []string{"inngest-middleware", "inngest-setup", "vertical-slice-architecture", "core-web-vitals", "fixing-motion-performance", "frontend-docs", "motion", "react-hook-form-zod", "tanstack-table", "wcag-audit-patterns", "web-design-guidelines", "golang-lint", "fastapi", "developing-with-streamlit", "clap-rust", "cut-release", "rust-cli", "bubbletea", "architectural-analysis", "business-storyteller", "git-rebase", "typescript-advanced"}

func TestTheRequiredSkillsListNamesNoneOfTheTwentyTwoSkills(t *testing.T) {
	t.Parallel()
	catalog := mustEmbeddedCatalog(t)
	list, err := catalog.RequiredSkillsList()
	if err != nil {
		t.Fatal(err)
	}
	for _, module := range list.Modules {
		for _, name := range cutSkillNames {
			if slices.Contains(module.Skills, name) {
				t.Errorf("module %s requires %s", module.Module, name)
			}
		}
	}
	for _, profile := range catalog.ProfileIDs() {
		modules, ok := catalog.OrderedModules(profile)
		if !ok {
			t.Fatalf("no modules for %s", profile)
		}
		dispatch := renderSkillDispatch(catalog, modules)
		for _, name := range cutSkillNames {
			if strings.Contains(dispatch, "`"+name+"`") {
				t.Errorf("profile %s dispatches %s", profile, name)
			}
		}
	}
}

func TestTheCutRetiresNoSkill(t *testing.T) {
	t.Parallel()
	for _, name := range cutSkillNames {
		if slices.Contains(RetiredSkills(), name) {
			t.Errorf("cut skill %s is retired", name)
		}
	}
}
