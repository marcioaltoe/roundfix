---
spec: 0430-a-machine-restricts-the-runtimes-its-runs-select
prd: _prd.md
created: 2026-12-07
---

# A machine restricts the runtimes its Runs select — Technical Spec

## Executive Summary

`runs.allowed_runtimes` joins the User-Config-only `runs` keys (`max_verifying`, `slot_wait`): the loader removes it from Project Config with the existing ignored-setting warning, validates its names, and keeps it on `Config.Runs`. `ResolveProfile` filters the resolved profile by it, so preflight, `profiles validate`, review and every Run read the same restricted profile through the function they already call. The trade-off is that a category can become empty on a restricted machine; it fails at resolution, before a Run exists, with a message naming the category and the list.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/cli.md`.
- Active ADR obligations: not applicable — ADR-0050's decision is unchanged; ADR Alternatives records why. Source: `docs/agents/domain.md`.
- Tooling authority: not applicable — no repository tooling changes. Source: `docs/agents/agent-instructions.md`.

## System Architecture

- Config key (`internal/config/config.go`). `Runs.AllowedRuntimes []string`, decoded from `runs.allowed_runtimes` in User Config; the Project Config value is removed with `warnIgnoredProjectSetting("runs.allowed_runtimes")`, beside `runs.slot_wait`. Validation refuses a name that is not a known ACP Runtime and a duplicate.
- Profile filter (`internal/config/profiles.go`, `ResolveProfile`). After the entry and any invocation override resolve, when the list is not empty, selections whose runtime the list does not name are dropped; a dropped preferred is replaced by the first allowed fallback; no allowed selection fails with Core Feature 3's message.
- Guide (`docs/user-guide/configuration.md`): the key under the `runs` table and a short section beside Machine Verification Capacity.

## Implementation Design

### Interfaces

```go
// internal/config
type RunsConfig struct {
    // existing fields ...
    AllowedRuntimes []string
}
```

### Data Models

None.

### API Contracts

1. API Contract 1, configuration warning: `config: runs.allowed_runtimes in Project Config is ignored; set runs.allowed_runtimes in User Config`, once per load, on standard error.
2. API Contract 2, resolution error: `profile <category> has no selection whose runtime runs.allowed_runtimes allows (<comma-separated list>)`.

### Surface Transcripts

None. API Contracts 1 and 2 fix the only new text; Build Order 1's tests assert both.

## Coverage Map

- Goal 1, Core Feature 1, Core Feature 4, Success Metric 3 → Config key.
- Goal 1, Core Feature 2, Core Feature 3, Success Metric 1, Success Metric 2, Success Metric 4 → Profile filter.
- Goal 1 → Guide.

Deviations from the PRD: None.

## Absence Evidence

1. `runs.allowed_runtimes` — command: `grep -rn "allowed_runtimes" internal docs`; result: no match.

## ADR Alternatives

- ADR-0050: not applicable — its decision is unchanged; preflight proves only the selections the resolved profile holds, and a fallback activates only among them.

## Integration Points

Adopters receive the key with the next release; an absent key changes nothing.

## Testing Approach

`internal/config` gets `TestAllowedRuntimesRestrictEveryResolvedProfile`: a User Config list of `codex` with a Project Config `codex` preferred and `claude` fallback resolves without the fallback; a `claude`-only category fails with API Contract 2; a dropped preferred promotes the first allowed fallback; the key in Project Config warns with API Contract 1 and changes nothing; an unknown name fails validation; an absent key leaves profiles unchanged. `internal/cli` gets a `profiles validate` case over a restricted User Config that lists no Claude tuple.

## Build Order

1. The key, the profile filter, their tests and the guide.
2. Final QA gate (depends on: 1).

## Risks & Considerations

- A machine restricted to one runtime loses fallbacks across runtimes; that is the owner's choice, and the error names it before any Run.

## Glossary

None.

## Decisions

None.
