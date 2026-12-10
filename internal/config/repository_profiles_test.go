package config

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"roundfix/internal/gittest"
)

func TestRepositoryProfilesFollowTheRecommendedProfile(t *testing.T) {
	t.Parallel()
	content, err := os.ReadFile(filepath.Join("..", "..", projectConfigName))
	if err != nil {
		t.Fatal(err)
	}
	home, work := t.TempDir(), t.TempDir()
	gittest.MarkRepository(t, work)
	if err := os.WriteFile(filepath.Join(work, projectConfigName), content, 0600); err != nil {
		t.Fatal(err)
	}
	// Use the Project Config parser, including its strict profile-key checks,
	// with only a temporary home and repository; loading needs no runtime or network.
	loaded, err := Load(LoadOptions{HomeDir: home, WorkDir: work, Stderr: io.Discard})
	if err != nil {
		t.Fatal(err)
	}
	// Delivery Base tuples remain explicit until the follow-up Spec on review restores universal adoption.
	implementationOnDeliveryBase := AgentSelectionProfile{Preferred: AgentSelection{Runtime: "codex", Model: "gpt-6.1-sol", ReasoningEffort: "high"}, Fallbacks: []AgentSelection{{Runtime: "claude", Model: "opus", ReasoningEffort: "high"}}}
	frontendOnDeliveryBase := AgentSelectionProfile{Preferred: AgentSelection{Runtime: "claude", Model: "opus", ReasoningEffort: "high"}, Fallbacks: []AgentSelection{{Runtime: "codex", Model: "gpt-6.1-sol", ReasoningEffort: "xhigh"}}}
	review20261117 := AgentSelectionProfile{Preferred: AgentSelection{Runtime: "codex", Model: "gpt-6-luna", ReasoningEffort: "max"}, Fallbacks: []AgentSelection{{Runtime: "codex", Model: "gpt-6.1-sol", ReasoningEffort: "high"}}}
	docsOnDeliveryBase := AgentSelectionProfile{Preferred: AgentSelection{Runtime: "codex", Model: "gpt-6.1-terra", ReasoningEffort: "high"}, Fallbacks: []AgentSelection{{Runtime: "claude", Model: "sonnet", ReasoningEffort: "high"}}}
	expected := map[WorkCategory]AgentSelectionProfile{CategoryGeneral: implementationOnDeliveryBase, CategoryBackend: implementationOnDeliveryBase, CategoryData: implementationOnDeliveryBase, CategoryInfra: implementationOnDeliveryBase, CategoryTest: implementationOnDeliveryBase, CategoryQA: implementationOnDeliveryBase, CategoryFrontend: frontendOnDeliveryBase, CategoryReview: review20261117, CategoryDocs: docsOnDeliveryBase}
	expected[CategoryChore], _ = RecommendedProfile(CategoryChore)
	configured := 0
	for _, category := range AllWorkCategories() {
		entry, ok := loaded.Config.Profiles[category]
		if !ok || entry.Source != ProfileSourceProject {
			continue
		}
		configured++
		t.Run(string(category), func(t *testing.T) {
			want, ok := expected[category]
			if !ok || !reflect.DeepEqual(entry.Profile, want) {
				t.Errorf("profile = %+v, want retained repository profile %+v (exists: %t)", entry.Profile, want, ok)
			}
			if entry.Deviation != nil {
				t.Errorf("repository profile carries a deviation: %+v", entry.Deviation)
			}
		})
	}
	if configured != len(expected) {
		t.Fatalf("repository defines %d profiles, want %d", configured, len(expected))
	}
}
