---
status: approved
granted: 2026-12-12
action: set the existing Codex implementation selections in Project Config to GPT-6.2 Sol at their existing efforts and update the two matching model expectations in the repository profile test
consuming: 0454-roundfix-runs-use-gpt-6-2-sol
paths:
  - .roundfixrc.yml
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0454

Marcio's decision of 2026-12-12, ai-memory message `01a26b2c-9faa-7062-a5ce-dbec79fbc94a`, says “Runs do roundfix: gpt-6.2-sol em high”. The Praetor's answer `01a26b33-a7b0-7f93-8893-aaa925df9082` to `01a26b2e-877a-76c0-a353-da665d7bb0a5` records the exact scope and asks to deliver the short Spec through merge without a release.

Change the model of the existing Codex implementation preferences at `high` and the frontend fallback at `xhigh`. Preserve the Claude, Terra, review and authoring selections. The two model expectations in `internal/config/repository_profiles_test.go` move with the Project Config. All assertions continue to compare the full profiles.

The Supervisor ran a Go overlay probe of `speccheck.GovernedPath` on 2026-12-12. It returned `true` for `.roundfixrc.yml` and `false` for `internal/config/repository_profiles_test.go`. Both files go through the same delivery Pull Request and the grant lands first. The delivery follows 0436. Of this Spec and 0453, the first ready plan goes first.
