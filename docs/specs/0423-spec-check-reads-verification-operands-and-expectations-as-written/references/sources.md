# Sources of Spec 0423

## 1. The maintainer's decision

ai-memory message `01a23494-62bd-7341-aaf6-1db9acb53397`, from the Praetor, 2026-12-01, verbatim:

```text
DECISÃO DE MARCIO
pedido: -
pergunta: Marcio, na sessão do Praetor: "Quero que coordene para que specs e implementações possíveis de serem realizadas nos projetos e que não interfiram no roadmap sempre estejam sendo feitas." Pergunta seguinte do Praetor: até onde o Praetor libera sem perguntar a cada Spec?
resposta: "Até o merge (Recomendado)"
alcance: o Praetor escolhe no backlog do projeto, fecha o plano e libera a fila até o merge, sem PEDIDO a cada Spec, para item que não interfere no roadmap. Release, deploy, SQL em produção, caminho protegido, ADR e mudança visível ao cliente continuam por PEDIDO DE DECISÃO. Registro: praetor docs/decisions/2026-12.md (21:56) e .agents/skills/praetor/references/trabalho-continuo.md.
quando: 01/12/2026 21:56 BRT

Aplicação à Spec 0423 (Praetor, 01/12 ~23:55 BRT): o plano está aceito. É a Spec fix "o spec check lê direito os operandos e as expectativas da Verification", com as entradas 11-19 e 11-24, até o merge e sem release. Ela não toca nenhum marco e ajuda todos os adotantes.
Condição: ela não disputa a máquina com a Run de um marco. Se a 0015 do Quaestor ou a 0227 do Vortex estiverem esperando vaga, a 0423 espera. Avise o merge com o commit no main.
```

## 2. The Quaestor's measurement (outside evidence)

The Quaestor project's Spec `0006-codigo-em-ingles`, corrective `task_03`, as the adopted 2026-11-24 entry records: an expectation sub-bullet under a command bullet held names between backticks; the Run's pre-work probe ran `chave` as a command and the Task failed with `Pre-work Verification unknown: runner could not observe a verdict for command "chave": command could not be executed (exit 127)`. The repository Roundfix did not build, gesttione-solutions/quaestor, fixed it in commits `f171a38` and `a8d1a75` (PR #28) by removing the backticks. The shape that failed, from the entry:

```text
- `<command>` — expected: ...
  - Esperado: o padrão traz `chave` e não repete `key`. ...
```
