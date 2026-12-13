# Pending activation of the Authoring Write Guard in this repository

The Supervisor owns the follow-up to retired Task 11 of Spec 0450. Marcio deferred actual Claude Code tests on 12 December 2026 at 22:25 BRT. This repository's `.claude/settings.json` stays byte-identical to the Delivery Base throughout 0450. The installer and its disposable fixtures confer no activation authority.

## Evidence before activation

After the server transition, no earlier than 14 December 2026 BRT, the Supervisor runs the opt-in test recorded in the Run Exemption Proof on the candidate proposed for activation. Use the pinned Claude ACP adapter, a real signed-in Claude Code session, the Run's runner and a disposable working directory. Keep the existing host permissions. Record the candidate identity, exact command, date, Claude Code and adapter versions, output and observation.

Require the test to pass and the prompted file to exist. Accept only a probe containing the exact Run Marker (`marker-seen`) or no probe file (`hooks-not-loaded`). An empty or incorrect marker, missing prompted file, skipped test, quota refusal or other failure leaves activation pending. A deferred record cannot establish safety. Track any needed fix in another Spec.

## Separate activation work

Track activation separately with authority for this repository's settings file. Only after the genuine successful proof, use `go run -buildvcs=false ./cmd/roundfix skills install --target project`. Require `Authoring Write Guard: .claude/settings.json entry added` and exactly one `PreToolUse` group on `Write|Edit` running `roundfix hook authoring-write || exit 0` with timeout 10. A second installation must report `unchanged`.

Preserve every other byte, including the Flow Command List, permission rules and personal hooks. Keep every other Harness Permission File and Governed Path unchanged. Stop and report drift. Keep this settings file outside the Adopter Maintenance Paths under ADR-0447. ADR-0493 governs the entry.
