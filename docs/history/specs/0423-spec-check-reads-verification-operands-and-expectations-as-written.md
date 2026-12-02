---
schema: roundfix/archive-record/v1
spec: 0423-spec-check-reads-verification-operands-and-expectations-as-written
title: '`spec check` reads Verification operands and expectations as written'
status: archived
created: "2026-12-01"
archived: "2026-12-02"
disposition: partial
source: docs/specs/0423-spec-check-reads-verification-operands-and-expectations-as-written
source_revision: 4959a02c74b22fa07c2f913e03e088b25aecb8d0
qa_task: task_02
qa_report: qa-report-2026-12-02.md
qa_verdict: partial
unproven: []
adrs: []
sources: []
regeneration: []
promoted: []
pull_request: "979"
type: fix
---

# `spec check` reads Verification operands and expectations as written

The shared Verification reader treats an overlong operand as absent and leaves indented expectations out of the probe command list. Fresh public-CLI evidence confirms both behaviors and the active corpus remains clean. The Archive Record should carry a qualifying partial caused only by the pre-PR Pull Request row. The offline archive plan (`docs/specs/0423-spec-check-reads-verification-operands-and-expectations-as-written/qa/evidence/qa-report-2026-12-02/archive-plan.txt` (not reachable from any branch or tag)) succeeded without contacting a judge. Its three reference candidates are adopted incident/authorization provenance, not new reusable guidance; no promotion is needed. No archive was performed.
