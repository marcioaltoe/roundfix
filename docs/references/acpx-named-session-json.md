# ACPX named session JSON

The [ACPX CLI documentation](https://github.com/openclaw/acpx/blob/main/docs/CLI.md#sessionsquery-command-output-behavior) describes JSON output from `sessions show` as a “full session record object.” The installed ACPX 0.27.1 emits an `acpx.session.v1` object with `acpxRecordId`, `acpSessionId`, the `acpx` selection metadata and a top-level `messages` array.

A read-only replay of `sessions show` on a completed review's named session produced valid JSON of 1,375,799 bytes and exited zero. The `messages` value occupied 1,328,962 bytes in compact JSON. The `acpx` value occupied 44,775 bytes. The literal shape included `"schema":"acpx.session.v1"` and `"messages":[`. The replay used the reviewed repository and the session name saved in the Pre-PR Review Record. This reference omits message contents, session identifiers and repository data.
