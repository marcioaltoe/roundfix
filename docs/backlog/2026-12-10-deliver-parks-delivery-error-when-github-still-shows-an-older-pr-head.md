---
type: fix
status: open
created: 2026-12-10
spec: null
reason: null
---

# Deliver parks a delivery error when GitHub still shows an older Pull Request head

## Symptom

On 2026-12-10 at 12:14 BRT the Delivery Queue parked Spec 0433 as
`delivery-error: find or create pull request: PR Head Branch is at "522b0c43…", expected "6dd7e7ed…"`.
The item's Pull Request (#1056) was opened by an earlier queue. The item branch
had been pushed at `6dd7e7ed`, and a minute later both the remote branch and
the Pull Request showed `6dd7e7ed`; a retry continued with no change to the item.

## Cause

`internal/delivery/engine.go` re-reads the Pull Request head until the check
timeout only while the head GitHub reports is one of the item's
`CandidateCommits`. `522b0c43` was the head an earlier queue recorded, so the
new queue's candidate history did not hold it, the loop did not wait, and the
first stale read became a delivery error.

## Expected

Before it parks `delivery-error` for a head mismatch, deliver re-reads the
Pull Request head with a short wait whenever the reported head is an ancestor
of the expected head, not only when it is a candidate of the current queue.
A head that is not an ancestor still parks at once.

Source: the Praetor, 2026-12-10, after the 0433 stop; an infrastructure stop
with no change to the item is retried and does not count toward the stop limit.
