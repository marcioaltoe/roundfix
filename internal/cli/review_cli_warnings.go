package cli

import (
	"regexp"
	"strings"
)

// codexCLIWarningPattern matches the warnings that the Codex CLI emits as
// WarningEvent messages and that the ACP adapter renders as agent text before
// the review answer. They are runtime notices, never part of the verdict:
//   - a resumed session whose recorded model differs from the current one;
//   - the project instruction budget (`project_doc_max_bytes`) truncating or
//     skipping instruction files, or the combined instructions exceeding it.
var codexCLIWarningPattern = regexp.MustCompile(`^(?:Warning:\s*)?(?:` +
	"This session was recorded with model `[^`]*` but is resuming with `[^`]*`\\..*" +
	`|Loaded only \d+ of \d+ bytes from .* under the \d+-byte project instruction budget\..*` +
	`|Skipped project instructions in environment .* because the \d+-byte budget was exhausted\..*` +
	`|The \d+-byte project instruction budget was exhausted before checking environment .*` +
	"|Combined user instructions use \\d+ bytes, above the \\d+-byte `project_doc_max_bytes` setting\\..*" +
	`)$`)

// stripLeadingCodexCLIWarnings removes the recognized Codex CLI warning lines,
// and the blank lines around them, that precede the review answer. Any other
// leading content is kept, so the classifier still refuses unaccounted text.
func stripLeadingCodexCLIWarnings(message string) string {
	lines := strings.Split(message, "\n")
	start := 0
	for start < len(lines) {
		line := strings.TrimSpace(lines[start])
		if line == "" || codexCLIWarningPattern.MatchString(line) {
			start++
			continue
		}
		break
	}
	if start == 0 {
		return message
	}
	return strings.Join(lines[start:], "\n")
}
