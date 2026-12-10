package baselineacp

import (
	"roundfix/internal/agent"
	"testing"
)

func TestAnalysisModelsAreInTheCodexModelCatalog(t *testing.T) {
	t.Parallel()
	for _, model := range []string{PreferredModel, FallbackModel} {
		t.Run(model, func(t *testing.T) {
			t.Parallel()
			for _, choice := range agent.ModelCatalog("codex") {
				if choice.Value == model {
					return
				}
			}
			t.Fatalf("analysis model %q is absent from Codex catalog", model)
		})
	}
}

func TestAnalysisModelSelections(t *testing.T) {
	t.Parallel()
	if PreferredModel != "gpt-6.2-sol" || FallbackModel != "gpt-6.1-sol" || PreferredModel == FallbackModel {
		t.Fatalf("analysis models = %q, %q", PreferredModel, FallbackModel)
	}
	for _, model := range []string{PreferredModel, FallbackModel} {
		selection := classificationRuntime(model)
		if selection.Model != model || selection.ReasoningEffort != "xhigh" {
			t.Fatalf("analysis selection = %#v", selection)
		}
	}
}
