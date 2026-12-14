// Suite: review selection retry policy.
// Boundary IN: public review commands in temporary repositories.
// Boundary OUT: persisted records, diagnostics, and fake session calls.
package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"roundfix/internal/agent"
)

// These are the runner's classified boundary values; the process/stream matrix
// in agent tests proves which failures acquire the terminal metadata.
func terminalReviewOptionFailure(method string, code int, work, sent bool) (agent.ExecuteResult, error) {
	protocol := &agent.ProtocolFailure{Step: "session/" + method, Code: -32001, Message: fmt.Sprintf("acpx selection rejection at session/%s JSON-RPC code -32001", method), PromptSent: sent}
	reason := "timeout"
	if code == 5 {
		reason = "all permissions denied"
	}
	var failure error = &agent.SelectionFailureError{Runtime: "codex", Reason: reason, Protocol: protocol}
	message := ""
	if work {
		failure = &agent.BatchFailureError{ExitCode: code, Reason: reason, Protocol: protocol}
		message = "retained work"
	}
	result := agent.ExecuteResult{Message: message, Output: "synthetic raw stream", Usage: agent.TurnUsage{Basis: agent.UsageBasisTurn, TotalTokens: 42}, ACPSessionID: "s-1"}
	return result, fmt.Errorf("wrapped prompt: %w", &agent.TerminalPromptError{Err: failure})
}

func TestReviewTerminalOptionRejectionRetainsAttempt(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"set_model", "set_config_option"} {
		for _, code := range []int{3, 5} {
			for _, work := range []bool{false, true} {
				for _, sent := range []bool{false, true} {
					for _, route := range []string{"fresh", "segment-first", "segment-later", "resumed", "resumed-fallback", "after-retry"} {
						t.Run(fmt.Sprintf("%s/exit-%d/work-%v/sent-%v/%s", method, code, work, sent, route), func(t *testing.T) {
							result, failure := terminalReviewOptionFailure(method, code, work, sent)
							r := newSessionReviewRunner()
							r.results = []reviewCommandRunResult{{result: result, err: failure}}
							fixture := retryReviewFixture(t, r)
							updateCommandDependenciesForTest(t, func(d *commandDependencies) { d.phaseNow = func() time.Time { return phasePromptNow } })
							wantAttempts, wantRetries, wantTokens := 1, 0, int64(42)
							switch route {
							case "segment-first", "segment-later":
								commitReviewSegments(t, fixture, 3)
								if route == "segment-later" {
									r.results = append([]reviewCommandRunResult{{result: agent.ExecuteResult{Message: "No findings.", ACPSessionID: "s-1"}}}, r.results...)
									wantAttempts = 2
								}
							case "after-retry":
								r.results = append([]reviewCommandRunResult{{err: retryProtocolFailure(false)}}, r.results...)
								wantAttempts, wantRetries = 2, 1
							case "resumed", "resumed-fallback":
								r.results = []reviewCommandRunResult{{result: agent.ExecuteResult{Message: sessionReviewFinding, ACPSessionID: "s-1"}}, {result: result, err: failure}}
								if route == "resumed-fallback" {
									r.prepareErrors = []error{retryProtocolFailure(false), retryProtocolFailure(false), nil}
								}
								_, first, _ := runLineageReview(t, fixture)
								if first.Outcome != reviewOutcomeFindings {
									t.Fatalf("first review=%+v", first)
								}
								commitLineageFile(t, fixture, "delta.txt", "fix\n")
							}
							priorCalls, priorPrepares := r.preparedCalls, r.prepareCalls
							priorRows := 0
							if strings.HasPrefix(route, "resumed") {
								priorRows = 1
							}
							var exit int
							var record reviewRecord
							var stderr string
							if strings.HasPrefix(route, "resumed") {
								exit, record, stderr = runLineageReview(t, fixture)
							} else {
								exit, record, stderr = fixture.run(t)
							}
							assertBlockedReviewCommand(t, exit, record, stderr, "review runtime failure:")
							if r.preparedCalls-priorCalls != wantAttempts || r.prepareCalls-priorPrepares != 1 || len(record.SelectionRetries) != wantRetries || strings.Count(stderr, "retrying selection") != wantRetries || strings.Contains(stderr, "activating fallback") {
								t.Errorf("attempts=%d preparations=%d retries=%+v stderr=%q", r.preparedCalls-priorCalls, r.prepareCalls-priorPrepares, record.SelectionRetries, stderr)
							}
							description, _ := agent.DescribeProtocolFailure(failure)
							if record.FailedStep != description.Step || record.AdapterMessage != description.Message || record.Usage == nil || record.Usage.TotalTokens == nil || *record.Usage.TotalTokens != wantTokens || record.Usage.ReportedPrompts != 1 || record.PermissionRefused {
								t.Fatalf("lost diagnostic or usage: %+v", record)
							}
							wantRecorded := 1
							if route == "segment-later" {
								wantRecorded = 2
							}
							if record.Usage.Prompts != wantRecorded {
								t.Errorf("usage=%+v", record.Usage)
							}
							rows := promptRecordRows(t, fixture.homeDir)
							if len(rows) != wantRecorded+priorRows || rows[len(rows)-1]["session"] != "s-1" {
								t.Errorf("attempt rows=%+v", rows)
							}
							if work {
								answer, err := os.ReadFile(record.AnswerPath)
								if err != nil || !strings.Contains(string(answer), "retained work") {
									t.Errorf("work=%q err=%v", answer, err)
								}
							}
							if route == "after-retry" {
								assertReviewRetry(t, record, stderr, "session/set_model", "adapter refused the request", 0)
							}
							if strings.HasPrefix(route, "resumed") && (!record.Lineage.Continued || record.Lineage.Round != 2) {
								t.Errorf("lineage=%+v", record.Lineage)
							}
							if route == "resumed-fallback" && (record.Lineage.Selection == nil || *record.Lineage.Selection != 1 || r.request.Runtime.Model != "fallback-model") {
								t.Errorf("lost resumed choice: %+v", record.Lineage)
							}
						})
					}
				}
			}
		}
	}
}

func TestReviewTerminalOptionRejectionPreservesDiagnosticsWithPromptTooLong(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"set_model", "set_config_option"} {
		for _, code := range []int{3, 5} {
			for _, overflow := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/exit-%d/overflow-%v", method, code, overflow), func(t *testing.T) {
					result, failure := terminalReviewOptionFailure(method, code, true, false)
					wantReason := "review runtime failure: " + failure.Error()
					if overflow {
						result.Message += "\nPrompt is too long"
						wantReason = "review prompt too long: Prompt is too long"
					}
					r := newSessionReviewRunner()
					r.results = []reviewCommandRunResult{{result: result, err: failure}}
					fixture := retryReviewFixture(t, r)
					updateCommandDependenciesForTest(t, func(d *commandDependencies) { d.phaseNow = func() time.Time { return phasePromptNow } })
					exit, record, stderr := fixture.run(t)
					assertBlockedReviewCommand(t, exit, record, stderr, wantReason)
					fixture.assertCandidate(t, record)
					if record.Reason != wantReason || record.PermissionRefused {
						t.Errorf("classification changed: %+v", record)
					}
					wantStep := "session/" + method
					wantMessage := "acpx selection rejection at " + wantStep + " JSON-RPC code -32001"
					if record.FailedStep != wantStep || record.AdapterMessage != wantMessage {
						t.Errorf("diagnostic = (%q, %q), want (%q, %q)", record.FailedStep, record.AdapterMessage, wantStep, wantMessage)
					}
					if r.preparedCalls != 1 || r.prepareCalls != 1 || len(record.SelectionRetries) != 0 || strings.Contains(stderr, "retrying selection") || strings.Contains(stderr, "activating fallback") || r.request.Runtime.Model != "preferred-model" {
						t.Errorf("attempts=%d preparations=%d retries=%+v model=%q stderr=%q", r.preparedCalls, r.prepareCalls, record.SelectionRetries, r.request.Runtime.Model, stderr)
					}
					if record.Usage == nil || record.Usage.TotalTokens == nil || *record.Usage.TotalTokens != 42 || record.Usage.Prompts != 1 || record.Usage.ReportedPrompts != 1 {
						t.Errorf("usage=%+v, want one reported prompt with 42 tokens", record.Usage)
					}
					rows := promptRecordRows(t, fixture.homeDir)
					if len(rows) != 1 || rows[0]["session"] != "s-1" {
						t.Errorf("attempt rows=%+v", rows)
					}
					answer, err := os.ReadFile(record.AnswerPath)
					if err != nil || string(answer) != result.Message {
						t.Errorf("work=%q err=%v, want %q", answer, err, result.Message)
					}
				})
			}
		}
	}
}

func TestReviewTerminalOptionRejectionDuringPreparation(t *testing.T) {
	t.Parallel()
	for _, resumed := range []bool{false, true} {
		t.Run(fmt.Sprintf("resumed-%v", resumed), func(t *testing.T) {
			_, failure := terminalReviewOptionFailure("set_model", 5, false, false)
			r := newSessionReviewRunner(sessionReviewFinding)
			fixture := retryReviewFixture(t, r)
			if resumed {
				runLineageReview(t, fixture)
				commitLineageFile(t, fixture, "delta.txt", "fix\n")
				r.prepareErrors = []error{nil, failure}
			} else {
				r.prepareErrors = []error{failure}
			}
			beforePrepares, beforePrompts := r.prepareCalls, r.preparedCalls
			var code int
			var record reviewRecord
			var stderr string
			if resumed {
				code, record, stderr = runLineageReview(t, fixture)
			} else {
				code, record, stderr = fixture.run(t)
			}
			assertBlockedReviewCommand(t, code, record, stderr, "review runtime failure:")
			if r.prepareCalls-beforePrepares != 1 || r.preparedCalls != beforePrompts || len(record.SelectionRetries) != 0 || strings.Contains(stderr, "retrying selection") || strings.Contains(stderr, "activating fallback") {
				t.Fatalf("runner=%+v record=%+v stderr=%q", r, record, stderr)
			}
		})
	}
}

func TestReviewTerminalMetadataIsIndependentOfDiagnostics(t *testing.T) {
	t.Parallel()
	for _, marked := range []bool{false, true} {
		for _, diagnostic := range []string{"absent", "empty", "text"} {
			t.Run(fmt.Sprintf("marked-%v/%s", marked, diagnostic), func(t *testing.T) {
				protocol := &agent.ProtocolFailure{Step: "session/set_model"}
				if diagnostic == "text" {
					protocol.Message = "timeout all permissions denied terminal prompt"
				} else if diagnostic == "absent" {
					protocol = nil
				}
				var failure error = &agent.SelectionFailureError{Runtime: "codex", Reason: "timeout", Protocol: protocol}
				if marked {
					failure = errors.Join(errors.New("outer failure"), &agent.TerminalPromptError{Err: failure})
				}
				r := &reviewCommandRunner{results: []reviewCommandRunResult{
					{result: agent.ExecuteResult{Output: "terminal session/prompt raw text", Usage: agent.TurnUsage{Basis: agent.UsageBasisTurn, TotalTokens: 42}}, err: failure},
					{result: agent.ExecuteResult{Message: "No findings."}},
				}}
				fixture := retryReviewFixture(t, r)
				code, record, stderr := fixture.run(t)
				wantAttempts, wantRetries := 1, 0
				if !marked && protocol != nil {
					wantAttempts, wantRetries = 2, 1
					if code != exitOK {
						t.Fatalf("exit=%d record=%+v", code, record)
					}
				} else {
					assertBlockedReviewCommand(t, code, record, stderr, "review runtime failure:")
				}
				if r.preparedCalls != wantAttempts || r.prepareCalls != 1 || len(record.SelectionRetries) != wantRetries || strings.Contains(stderr, "activating fallback") {
					t.Fatalf("attempts=%d retries=%+v stderr=%q", r.preparedCalls, record.SelectionRetries, stderr)
				}
			})
		}
	}
}

func retryProtocolFailure(sent bool) error {
	step := "session/set_model"
	if sent {
		step = "session/prompt"
	}
	return &agent.SelectionFailureError{Runtime: "codex", Reason: "agent/protocol error", Protocol: &agent.ProtocolFailure{Step: step, Message: "adapter refused the request", Code: -32603, PromptSent: sent}}
}

func retryReviewFixture(t *testing.T, runner agent.Runner) reviewCommandFixture {
	t.Helper()
	fixture := newReviewCommandFixture(t, "codex", runner)
	writeReviewCommandProfileConfig(t, fixture.repository, "codex", fixture.artifactDir, "codex", "codex")

	return fixture
}

func assertReviewRetry(t *testing.T, record reviewRecord, stderr, step, message string, selection int) {
	t.Helper()
	want := []reviewSelectionRetry{{Selection: selection, Step: step, Message: message}}
	if !reflect.DeepEqual(record.SelectionRetries, want) {
		t.Fatalf("retries=%+v want=%+v", record.SelectionRetries, want)
	}
	notice := "roundfix: review Agent Selection failed before the prompt at " + step + " (" + message + "); retrying selection "
	if strings.Count(stderr, notice) != 1 {
		t.Fatalf("retry notice missing or repeated: %q", stderr)
	}
	if record.Provider != "codex" || record.Outcome == reviewOutcomeOmitted {
		t.Fatalf("failure changed policy: %+v", record)
	}
}

func TestReviewRetriesASelectionFailureBeforeThePromptOnce(t *testing.T) {
	t.Parallel()
	r := newSessionReviewRunner("No findings.")
	r.prepareErrors = []error{&agent.SelectionFailureError{Runtime: "codex", Reason: "adapter startup"}, nil}
	fixture := retryReviewFixture(t, r)
	code, record, stderr := fixture.run(t)
	if code != exitOK || record.Outcome != reviewOutcomeReviewed || len(r.prepares) != 2 || len(r.runs) != 1 {
		t.Fatalf("exit=%d record=%+v prepares=%+v runs=%+v", code, record, r.prepares, r.runs)
	}
	if !reflect.DeepEqual(r.prepares[0].Runtime, r.prepares[1].Runtime) || r.prepares[0].Session != r.prepares[1].Session || len(r.ends) != 2 || r.ends[0] != r.prepares[0].Session || r.events[1] != "end:"+r.prepares[0].Session.Name {
		t.Fatalf("retry did not close and prepare the same selection: prepares=%+v ends=%+v events=%+v", r.prepares, r.ends, r.events)
	}
	assertReviewRetry(t, record, stderr, "session setup", "", 0)
	if strings.Contains(stderr, "activating fallback") || record.FailedStep != "" || record.AdapterMessage != "" {
		t.Fatalf("unexpected failure metadata: %+v stderr=%q", record, stderr)
	}
}

func TestReviewRetriesAPromptProcessThatFailedBeforeSessionPrompt(t *testing.T) {
	t.Parallel()
	r := newSessionReviewRunner("", "No findings.")
	r.results[0].err = retryProtocolFailure(false)
	fixture := retryReviewFixture(t, r)
	code, record, stderr := fixture.run(t)
	if code != exitOK || record.Outcome != reviewOutcomeReviewed || len(r.prepares) != 1 || len(r.runs) != 2 || r.runs[0].Session != r.runs[1].Session || !reflect.DeepEqual(r.runs[0].Runtime, r.runs[1].Runtime) {
		t.Fatalf("exit=%d record=%+v prepares=%+v runs=%+v", code, record, r.prepares, r.runs)
	}
	assertReviewRetry(t, record, stderr, "session/set_model", "adapter refused the request", 0)
	if strings.Contains(stderr, "activating fallback") {
		t.Fatalf("unexpected fallback: %q", stderr)
	}
}

func TestReviewNeverRetriesAfterSessionPromptWasSent(t *testing.T) {
	t.Parallel()
	r := &reviewCommandRunner{results: []reviewCommandRunResult{{err: retryProtocolFailure(true)}}}
	fixture := retryReviewFixture(t, r)
	code, record, stderr := fixture.run(t)
	assertBlockedReviewCommand(t, code, record, stderr, "review runtime failure:")
	if r.prepareCalls != 1 || r.preparedCalls != 1 || record.FailedStep != "session/prompt" || record.AdapterMessage != "adapter refused the request" || len(record.SelectionRetries) != 0 || strings.Contains(stderr, "retrying selection") || strings.Contains(stderr, "activating fallback") {
		t.Fatalf("record=%+v calls=%d/%d stderr=%q", record, r.prepareCalls, r.preparedCalls, stderr)
	}
}

func TestReviewActivatesTheFallbackAfterTheRetryFails(t *testing.T) {
	t.Parallel()
	for _, phase := range []string{"preparation", "prompt"} {
		t.Run(phase, func(t *testing.T) {
			r := newSessionReviewRunner("No findings.")
			if phase == "preparation" {
				r.prepareErrors = []error{retryProtocolFailure(false), retryProtocolFailure(false), nil}
			} else {
				r.results = []reviewCommandRunResult{{err: retryProtocolFailure(false)}, {err: retryProtocolFailure(false)}, {result: agent.ExecuteResult{Message: "No findings."}}}
			}
			fixture := retryReviewFixture(t, r)
			code, record, stderr := fixture.run(t)
			if code != exitOK || record.Outcome != reviewOutcomeReviewed || record.Lineage.Selection == nil || *record.Lineage.Selection != 1 || r.request.Runtime.Model != "fallback-model" {
				t.Fatalf("exit=%d record=%+v request=%+v", code, record, r.request)
			}
			assertReviewRetry(t, record, stderr, "session/set_model", "adapter refused the request", 0)
			if strings.Count(stderr, "activating fallback 1") != 1 || strings.Index(stderr, "retrying selection") > strings.Index(stderr, "activating fallback") {
				t.Fatalf("stderr=%q", stderr)
			}
			if phase == "preparation" && (len(r.prepares) != 3 || len(r.runs) != 1) || phase == "prompt" && (len(r.prepares) != 2 || len(r.runs) != 3) {
				t.Fatalf("prepares=%+v runs=%+v", r.prepares, r.runs)
			}
		})
	}
}

func TestReviewBlocksAfterTheRetryFailsWithoutFallback(t *testing.T) {
	t.Parallel()
	// Profiles require a fallback, so exercise the last selection with no fallback left.
	for _, phase := range []string{"preparation", "prompt"} {
		t.Run(phase, func(t *testing.T) {
			r := &reviewCommandRunner{}
			failures := []error{retryProtocolFailure(false), retryProtocolFailure(false), retryProtocolFailure(false), retryProtocolFailure(false)}
			if phase == "preparation" {
				r.prepareErrors = failures
			} else {
				for _, err := range failures {
					r.results = append(r.results, reviewCommandRunResult{err: err})
				}
			}
			fixture := retryReviewFixture(t, r)
			code, record, stderr := fixture.run(t)
			assertBlockedReviewCommand(t, code, record, stderr, "review runtime failure:")
			want := []reviewSelectionRetry{
				{Selection: 0, Step: "session/set_model", Message: "adapter refused the request"},
				{Selection: 1, Step: "session/set_model", Message: "adapter refused the request"},
			}
			if !reflect.DeepEqual(record.SelectionRetries, want) || record.Provider != "codex" || !strings.HasSuffix(record.Reason, " (after one automatic retry before the prompt)") || record.FailedStep != "session/set_model" || record.AdapterMessage != "adapter refused the request" || strings.Count(stderr, "retrying selection") != 2 || strings.Count(stderr, "activating fallback") != 1 {
				t.Fatalf("record=%+v stderr=%q", record, stderr)
			}
			if phase == "preparation" && (r.prepareCalls != 4 || r.preparedCalls != 0) || phase == "prompt" && (r.prepareCalls != 2 || r.preparedCalls != 4) {
				t.Fatalf("calls=%d/%d", r.prepareCalls, r.preparedCalls)
			}
		})
	}
}

func TestReviewDoesNotRetryAGenericPreparationError(t *testing.T) {
	t.Parallel()
	r := &reviewCommandRunner{prepareErrors: []error{errors.New("session filesystem unavailable")}}
	fixture := retryReviewFixture(t, r)
	code, record, stderr := fixture.run(t)
	assertBlockedReviewCommand(t, code, record, stderr, "review runtime failure: session filesystem unavailable")
	if r.prepareCalls != 1 || r.preparedCalls != 0 || len(record.SelectionRetries) != 0 || record.FailedStep != "" || strings.Contains(stderr, "retrying selection") || strings.Contains(stderr, "activating fallback") {
		t.Fatalf("record=%+v calls=%d/%d stderr=%q", record, r.prepareCalls, r.preparedCalls, stderr)
	}
}

func TestReviewRoundTwoRetriesAResumedPromptBeforeSessionPrompt(t *testing.T) {
	t.Parallel()
	r := newSessionReviewRunner(sessionReviewFinding, "", "No findings.")
	r.results[1].err = retryProtocolFailure(false)
	fixture := retryReviewFixture(t, r)
	_, first, _ := runLineageReview(t, fixture)
	commitLineageFile(t, fixture, "delta.txt", "fix\n")
	code, record, stderr := runLineageReview(t, fixture)
	if code != exitOK || record.Outcome != reviewOutcomeReviewed || record.Lineage.Round != 2 || !record.Lineage.Continued || len(r.prepares) != 2 || len(r.runs) != 3 || r.runs[1].Session.Name != first.Lineage.Session || r.runs[1].Session != r.runs[2].Session || len(r.ends) != 1 {
		t.Fatalf("exit=%d record=%+v prepares=%+v runs=%+v ends=%+v", code, record, r.prepares, r.runs, r.ends)
	}
	assertReviewRetry(t, record, stderr, "session/set_model", "adapter refused the request", 0)
	if strings.Contains(stderr, "activating fallback") {
		t.Fatalf("stderr=%q", stderr)
	}
}

func TestReviewSelectionRetryStopsOnCancellationOrUnplacedPromptFailure(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		err  error
	}{
		{"canceled", errors.Join(retryProtocolFailure(false), context.Canceled)},
		{"deadline", errors.Join(retryProtocolFailure(false), context.DeadlineExceeded)},
		{"unplaced", &agent.SelectionFailureError{Runtime: "codex", Reason: "unknown prompt failure"}},
	} {
		for _, phase := range []string{"preparation", "prompt"} {
			if phase == "preparation" && test.name == "unplaced" {
				continue
			}
			t.Run(test.name+"/"+phase, func(t *testing.T) {
				r := &reviewCommandRunner{}
				if phase == "preparation" {
					r.prepareErrors = []error{test.err}
				} else {
					r.results = []reviewCommandRunResult{{err: test.err}}
				}
				fixture := retryReviewFixture(t, r)
				code, record, stderr := fixture.run(t)
				if code != exitPreflight || record.Outcome != reviewOutcomeBlocked || record.Provider != "codex" || len(record.SelectionRetries) != 0 || r.prepareCalls != 1 || r.preparedCalls > 1 || strings.Contains(stderr, "retrying selection") || strings.Contains(stderr, "activating fallback") {
					t.Fatalf("exit=%d record=%+v calls=%d/%d stderr=%q", code, record, r.prepareCalls, r.preparedCalls, stderr)
				}
			})
		}
	}
}

func TestReviewSelectionRetryBudgetSpansPreparationAndPrompt(t *testing.T) {
	t.Parallel()
	r := newSessionReviewRunner("", "No findings.")
	r.prepareErrors = []error{retryProtocolFailure(false), nil}
	r.results[0].err = retryProtocolFailure(false)
	fixture := retryReviewFixture(t, r)
	code, record, stderr := fixture.run(t)
	if code != exitOK || record.Outcome != reviewOutcomeReviewed || len(r.prepares) != 3 || len(r.runs) != 2 || r.runs[0].Runtime.Model != "preferred-model" || r.runs[1].Runtime.Model != "fallback-model" {
		t.Fatalf("exit=%d record=%+v prepares=%+v runs=%+v", code, record, r.prepares, r.runs)
	}
	assertReviewRetry(t, record, stderr, "session/set_model", "adapter refused the request", 0)
}

func TestReviewFailureAfterRetryDoesNotActivateFallbackAfterPrompt(t *testing.T) {
	t.Parallel()
	r := &reviewCommandRunner{results: []reviewCommandRunResult{{err: retryProtocolFailure(false)}, {err: retryProtocolFailure(true)}}}
	fixture := retryReviewFixture(t, r)
	code, record, stderr := fixture.run(t)
	assertBlockedReviewCommand(t, code, record, stderr, "review runtime failure:")
	assertReviewRetry(t, record, stderr, "session/set_model", "adapter refused the request", 0)
	if r.prepareCalls != 1 || r.preparedCalls != 2 || record.FailedStep != "session/prompt" || !strings.HasSuffix(record.Reason, " (after one automatic retry before the prompt)") || strings.Contains(stderr, "activating fallback") {
		t.Fatalf("record=%+v calls=%d/%d stderr=%q", record, r.prepareCalls, r.preparedCalls, stderr)
	}
}

func TestReviewPreviousSelectionRetryDoesNotSuffixUnretriedFallbackFailure(t *testing.T) {
	t.Parallel()
	r := &reviewCommandRunner{prepareErrors: []error{retryProtocolFailure(false), retryProtocolFailure(false)}, results: []reviewCommandRunResult{{err: retryProtocolFailure(true)}}}
	fixture := retryReviewFixture(t, r)
	code, record, stderr := fixture.run(t)
	assertBlockedReviewCommand(t, code, record, stderr, "review runtime failure:")
	assertReviewRetry(t, record, stderr, "session/set_model", "adapter refused the request", 0)
	if r.prepareCalls != 3 || r.preparedCalls != 1 || record.FailedStep != "session/prompt" || strings.Contains(record.Reason, "after one automatic retry") {
		t.Fatalf("record=%+v calls=%d/%d", record, r.prepareCalls, r.preparedCalls)
	}
}
