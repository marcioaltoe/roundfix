package spec

import "strings"

// DecisionsNeeded returns the non-empty Decision Needed Lines in Result order.
func DecisionsNeeded(content string) []string {
	var questions []string
	inResult := false
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			inResult = false
		}
		if strings.HasPrefix(line, "## ") {
			inResult = strings.TrimSpace(strings.TrimPrefix(line, "## ")) == "Result"
			continue
		}
		if !inResult {
			continue
		}
		if len(line) > 1 && strings.ContainsAny(line[:1], "-*+") && (line[1] == ' ' || line[1] == '\t') {
			line = strings.TrimSpace(line[1:])
		}
		if question, ok := strings.CutPrefix(line, "Decision needed:"); ok {
			if question = strings.TrimSpace(question); question != "" {
				questions = append(questions, question)
			}
		}
	}
	return questions
}
