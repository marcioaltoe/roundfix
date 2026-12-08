# Sources: the review selection

Evidence behind the PRD and the TechSpec of this Spec.

## The maintainer's decisions

Both arrived on 2026-12-07 as ai-memory messages from the Praetor, and the
Supervisor's brief of the same day quotes them.

- **Decision `01a252e5`, 20:44 BRT.** Answer: "Medir e decidir (Recomendado)".
  Scope, verbatim: "O modelo e o esforço da revisão ficam em aberto até a
  medição: rode a revisão no Sol (low) e no Terra (gpt-6.1-terra, medium e
  high) sobre os mesmos 5 a 10 PRs já mesclados com defeitos conhecidos.
  [...] Marcio escolhe o perfil final pela tabela; não fixe o modelo antes
  disso." The same answer authorizes the protected paths of Spec 0432, the
  `review` and `chore` profiles of this repository's `.roundfixrc.yml`
  included. The whole message is quoted in Spec 0432's authorization record,
  [`_authorization.md`](../../0432-review-runs-on-sol-and-doctor-checks-the-model-declaration/_authorization.md).
- **Decision `01a2531d`, 21:47 BRT.** Question, verbatim: "Roundfix, modelo da
  revisão de código (8 PRs com defeito conhecido): Sol low achou 2/8
  conhecidos + 17 reais, 16 ruídos, ~5,8 créditos e ~103 s por PR; Terra
  medium/high 0/8, 5 e 7 reais, 2 e 3 ruídos, ~1,4 crédito e ~48 s por PR; as
  três deixaram passar 6/8. Qual fica na revisão?" Answer: "Sol low
  (Recomendado)", which is `gpt-6.2-sol` at `low` with the fallback
  `gpt-6.1-sol` at `high` on the same runtime. Scope, as the brief gives it:
  open the follow-up Spec that changes the `review` selection in the
  Recommended Profile and in the `review` profile of this repository's
  `.roundfixrc.yml`, inside the path authorization of decision `01a252e5`;
  the plan goes to the Praetor; no other project changes by itself, and each
  receives the new recommendation through the Update Check.

## The measurement

[review-measurement.md](review-measurement.md) holds the method, the summary
the maintainer chose from, the eight Pull Requests and every finding with its
class.

## Rates and efforts

Spec 0432's
[sources](../../0432-review-runs-on-sol-and-doctor-checks-the-model-declaration/references/sources.md)
record the Codex rate card and the account's model list, read on 2026-12-07:
`gpt-6.2-sol` and `gpt-6.1-sol` cost 50, 2.5 and 250 credits per million
tokens of input, cached input and output, `gpt-6.1-terra` costs 25, 1.25 and
125, and the account's reasoning efforts go from `low` to `ultra`.

## Where the review selection is stated

Read on 2026-12-07 in the plan branch of Spec 0432, before its first Task
runs. Line numbers are of that state and move when Spec 0432 is delivered.

| Place | What it states |
| --- | --- |
| `internal/config/recommendations.go:6-7`, `:48-57`, `:80` | the snapshot constant, the `review` entry and the rationale constant `fastWorkRationale` |
| `internal/config/recommended_profile_test.go:13-25` | the snapshot literal and the `review` row; Spec 0432 adds `TestRecommendedProfileRecommendsNoLuna` here |
| `internal/agent/catalog.go:12-16`, `internal/agent/agent_test.go:162` | the Model Catalog descriptions and the test that copies them |
| `internal/cli/profiles_show_recommended_test.go` | Spec 0432 adds `TestProfilesShowPrintsTheReviewBlockOfTheSnapshot` here |
| `internal/docscontract/model_selection_test.go:35-42` | reads the Recommended Profile and requires the model reference to state each selection |
| `docs/references/model-selection.md:9-27`, `:53-77` | the date lines, the `review` row, the rationale and the history heading |
| `docs/user-guide/configuration.md:555`, `:796-802`, `:871` | a YAML example, the `review` line, the catalog list and the snapshot date |
| `docs/user-guide/usage.md:88-89`, `:135`, `:144`, `:190` | the same four |
| `.agents/skills/roundfix/references/profiles.md:15-21`, `:83`, `:103`, and its copy under `skills/roundfix/` | the same four |
| `.roundfixrc.yml:75-77`, `:137-145` | the header comment and the `review` profile |

`internal/cli/cli_test.go` pins `gpt-6.1-sol` three times, for `backend`,
`data` and `general`, and reads the snapshot date from the constant. It holds
no pin of the `review` selection, so this Spec does not change it.

The reasoning effort `low` is already valid: `internal/config/authoring.go`
and the picker list in `internal/cli/cli.go` accept `low`, `medium`, `high`,
`xhigh` and `max`. No code requires a `review` effort of `max`, and a Model
Catalog entry carries no list of efforts.
