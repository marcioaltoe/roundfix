---
schema: roundfix/archive-record/v1
spec: 0427-the-roundfix-skill-deliver-reference-names-the-decision-needed-line
title: The roundfix skill's deliver reference names the Decision Needed Line
status: archived
created: "2026-12-06"
archived: "2026-12-06"
disposition: no-qa
source: docs/specs/0427-the-roundfix-skill-deliver-reference-names-the-decision-needed-line
source_revision: b1dc1e9bf4bedcac8af05800d297774eb27a13e9
qa_task: ""
qa_report: ""
qa_verdict: ""
unproven: []
adrs: []
sources: []
regeneration: []
promoted: []
pull_request: "993"
type: fix
---

# The roundfix skill's deliver reference names the Decision Needed Line

Spec 0426 made `roundfix deliver status` print `Decision needed: <slug> <task>: <question>` and documented the line in the deliver guide. The roundfix skill's deliver reference, which a Supervisor session reads when it follows a Delivery Queue, describes every other status line and says nothing of this one, because its protected path was outside Spec 0426's authorization. After this Spec the reference carries the same paragraph as the guide, its mirror matches, and the skill's version is recorded.
