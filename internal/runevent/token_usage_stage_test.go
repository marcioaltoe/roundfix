package runevent

import "testing"

func TestTokenUsageStageReadsLegacyScopes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ scope, want string }{{"task", "task"}, {"qa", "qa"}, {"review", "review"}, {"session", "task"}} {
		if got := TokenUsageStage("", tc.scope); got != tc.want {
			t.Errorf("scope %s: got %s want %s", tc.scope, got, tc.want)
		}
		if got := TokenUsageStage("repair", tc.scope); got != "repair" {
			t.Errorf("explicit repair lost: %s", got)
		}
	}
}
