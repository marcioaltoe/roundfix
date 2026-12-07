# Sources — Spec 0430

## 1. Maintainer's decision

`01a25256-0d48-78b0-90a7-5e17918ee9a0`, relayed by the Praetor through ai-memory, 2026-12-07 18:08 BRT, verbatim:

> DECISÃO DE MARCIO
> pedido: -
> pergunta: (aviso de Marcio na sessão do Praetor) uso do Codex na fila de implementação do Roundfix no droplet dev-runs-test.
> resposta: "Só ressalte ao Roundfix que a fila de implementação só deve seguir com o uso do Codex."
> alcance: a fila liberada pela DECISÃO 01a2524d (implementações, correções, releases npm no droplet) só anda com as tasks de implementação executadas pelo Codex. Se o Codex não estiver disponível ou falhar no droplet, a fila PARA e o Roundfix avisa o Praetor; não cai para outro agente/harness. Prove o uso do Codex no primeiro task (agente e modelo registrados no log do Run) e mande a prova à caixa default/praetor.
> quando: 07/12/2026 18:08 BRT

The Praetor, 2026-12-07 18:27 and 18:36 BRT, asked to cut the fallback at its source on the droplet only, without changing the repository's `.roundfixrc.yml`, and, since no such path exists, to plan this Spec.

## 2. What the product does today

- `docs/user-guide/configuration.md`, "Sources and precedence": built-in defaults, then User Config, then Project Config, then CLI flags, later sources overriding earlier ones per key. A User Config cannot remove the fallbacks a Project Config declares.
- The repository's `.roundfixrc.yml` declares `claude/opus` as the fallback of the `general`, `backend` and `qa` categories, preferred `codex/gpt-6.1-sol`.
- `roundfix profiles validate` on the droplet `dev-runs-test`, 2026-12-07 17:52 BRT, proves six tuples, two of them Claude: `claude / opus / high — passed`, `claude / sonnet / high — passed`.
- ADR-0050: a selection that fails before its first Agent prompt activates the next proven Fallback Selection, including a different ACP Runtime.
