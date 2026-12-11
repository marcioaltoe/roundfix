# Diagnóstico de tokens — Roundfix e sessões supervisoras (07/12 18:00 → 10/12 18:00 BRT)

Medido por script, sem releitura por modelo.
- Claude: transcritos do Claude Code no mini (~/.claude/projects/**/*.jsonl, deduplicados por message id + requestId). Peso em equivalente de entrada: entrada 1, escrita de cache 1,25, leitura de cache 0,1, saída 5. Total 741,0M ponderados (bruto: 3,9 bilhões, dos quais 96% leitura de cache).
- Runs: tabela run_token_usage de ~/.roundfix/roundfix.db no mini e no droplet.
- Scripts: claude_usage.py, claude_usage2.py, sub_usage.py, q1.sql, q2.sql (scratchpad da sessão Roundfix).

Fato que muda o alvo: os Runs do Roundfix não gastaram Claude. Mini: 93 Runs, 709M tokens, todos Codex gpt-6.1-sol (547M) ou DeepSeek via OpenCode (162M). Droplet: 54 Runs, 148M, todos Codex; o único Run em Claude (0438, hoje) caiu na cota sem gastar.

| # | Ralo | Conta | Medida | Parte |
|---|------|-------|--------|-------|
| 1 | Sessão principal do Indexus (2 sessões, 4.647 chamadas, contexto médio 257k) | Claude | 146,2M pond. | 19,7% |
| 2 | Sessão principal do Praetor (46 sessões, 4.622 chamadas, contexto médio 212k; 583 prompts do laço, 229 notificações, 126 mensagens) | Claude | 127,6M pond. | 17,2% |
| 3 | Subagentes de autoria (Idea/PRD/TechSpec/Tasks; maior: techspec-author do quaestor-legacy em Fable, 48,0M) | Claude | 100,8M pond. | 13,6% |
| 4 | Subagentes ad hoc general-purpose e fork (fork herda a conversa: quaestor-legacy 18,2M) | Claude | 97,8M pond. | 13,2% |
| 5 | Sessão principal do quaestor-legacy (2.429 chamadas, contexto médio 272k) | Claude | 83,0M pond. | 11,2% |
| 6 | Sessão principal do Roundfix (2.530 chamadas, contexto médio 256k) | Claude | 79,8M pond. | 10,8% |
| 7 | Subagentes de pesquisa em Sonnet (roundfix-researcher 1.530 chamadas no Roundfix, 35,2M) | Claude | 68,6M pond. | 9,3% |
| 8 | Runs Unresolved no mini (43 Runs; maiores: Indexus 0098 84M em 3 Runs, 0097 62M em 5, quaestor-legacy 0139 61M em 6, Indexus 0095 44M em 5) | Codex/DeepSeek | 426M brutos | 60% dos Runs do mini |
| 9 | Runs Unresolved no droplet (45 Runs, Specs do Roundfix) | Codex | 140M brutos | 95% dos Runs do droplet |
| 10 | Acordar por vigia: notificações de tarefa em segundo plano nas sessões principais (Indexus 411, Roundfix 230, Praetor 229, quaestor-legacy 165); cada acordar relê 210–270k de contexto | Claude | dentro de 1, 2, 5 e 6 | — |

Causa comum dos ralos 1, 2, 5, 6 e 10: autoCompactWindow "auto" em ~/.claude/settings.json (Opus, Sonnet e Fable), contra a Janela de Auto-Compactação Recomendada de no máximo 300k do próprio Roundfix; a sessão só compacta perto do limite do modelo e cada chamada relê o contexto inteiro.

Não medido: o gasto por estágio dentro de cada Run (implement × review × QA no run_token_usage só aparecem task e qa; o review pré-PR não grava uso) e a causa de cada Unresolved (exige ler eventos por Run; fica para a Spec do item (d)).
