package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"roundfix/internal/daemon"
	"roundfix/internal/delivery"
	"roundfix/internal/phaserecord"
	"roundfix/internal/runcause"
	"roundfix/internal/runevent"
	"roundfix/internal/store"
)

type deliveryVerificationEvidence struct {
	Task           string `json:"task"`
	Phase          string `json:"phase"`
	Status         string `json:"status"`
	FailureKind    string `json:"failure_kind"`
	Attempt        int    `json:"attempt"`
	Verdict        string `json:"verdict"`
	Command        string `json:"command"`
	Diagnostic     string `json:"diagnostic_path"`
	Classification string `json:"classification"`
	Rerun          bool   `json:"rerun"`
	KeptWork       *bool  `json:"kept_work"`
}

// VerificationRerunCandidate requires retained evidence for every failed command
// of the last attempt, and a settlement that explicitly records handed-back work.
// A rerun settles every dirty path of the Run Worktree as the Task's own, so
// the candidate must be the only failed Task whose work stayed in that
// worktree. A failed Task that recorded no kept work does not count; one
// from before that record counts. A Task Worktree still on disk holds edits
// the rerun never sees, so its Task is never a candidate.
func (workflow *commandDeliveryWorkflow) VerificationRerunCandidate(ctx context.Context, runID string) (string, error) {
	run, found, err := workflow.store.Run(ctx, runID)
	if err != nil {
		return "", fmt.Errorf("read rerun Run: %w", err)
	}
	if !found || run.State == store.StateActive {
		return "", nil
	}
	if info, err := os.Stat(run.WorkDir); err != nil || !info.IsDir() {
		return "", nil
	}
	events, err := workflow.store.RunEventsOfKinds(ctx, runID, runevent.KindDaemonTask, runevent.KindDaemonVerification)
	if err != nil {
		return "", fmt.Errorf("read rerun evidence: %w", err)
	}
	settlements := map[string]deliveryVerificationEvidence{}
	attempts := map[string]int{}
	var evidence []deliveryVerificationEvidence
	var order []string
	for _, event := range events {
		var payload deliveryVerificationEvidence
		if err := json.Unmarshal(event.Event.Payload, &payload); err != nil {
			return "", fmt.Errorf("decode rerun evidence: %w", err)
		}
		if payload.Task == "" {
			payload.Task = event.Event.ReviewIssue
		}
		if event.Event.Kind == runevent.KindDaemonTask && payload.Phase == "settled" {
			if _, exists := settlements[payload.Task]; !exists {
				order = append(order, payload.Task)
			}
			settlements[payload.Task] = payload
		}
		if event.Event.Kind == runevent.KindDaemonVerification {
			evidence = append(evidence, payload)
			attempts[payload.Task] = max(attempts[payload.Task], payload.Attempt)
		}
	}
	var failedTasks []string
	for _, task := range order {
		settled := settlements[task]
		if settled.Status != "failed" || (settled.KeptWork != nil && !*settled.KeptWork) {
			continue
		}
		path, ok := taskSessionWorkDir(run, task)
		if !ok {
			return "", nil
		}
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			continue // Its work is in its own Task Worktree, not the Run Worktree.
		}
		failedTasks = append(failedTasks, task)
	}
	if len(failedTasks) != 1 {
		return "", nil
	}
	table, err := runcause.Load()
	if err != nil {
		return "", err
	}
	for _, task := range failedTasks {
		settled := settlements[task]
		if settled.FailureKind != "verification" {
			continue
		}
		failed, eligible, verdict := 0, true, ""
		for _, event := range evidence {
			if event.Task != task || event.Attempt != attempts[task] {
				continue
			}
			if event.Phase == "verdict" {
				verdict = event.Verdict
			}
			if event.Phase != "failed" {
				continue
			}
			failed++
			// Even temporary failures require their diagnostics to still exist.
			diagnostic, found, err := runcause.ReadDiagnosticTail(run, workflow.loaded.HomeDir, event.Diagnostic, table.DiagnosticTailBytes)
			if err != nil || !found {
				// Unreadable evidence makes the Task ineligible; the ordinary retry runs.
				eligible = false
				break
			}
			switch runevent.VerificationClassification(event.Classification) {
			case runevent.VerificationClassificationTemporary:
				continue
			case runevent.VerificationClassificationUnknown, runevent.VerificationClassificationPrecondition, runevent.VerificationClassificationVacuous:
				// An unobserved, refused or vacuous result never proves an environment cause.
				eligible = false
			}
			if !eligible {
				break
			}
			class, _, _ := table.Classify(runcause.Evidence{Diagnostic: diagnostic, Command: event.Command})
			if class != "environment" {
				eligible = false
				break
			}
		}
		if eligible && failed > 0 && verdict == "failed" {
			return task, nil
		}
	}
	return "", nil
}

func (workflow *commandDeliveryWorkflow) RerunTaskVerification(ctx context.Context, runID, taskID string) (delivery.VerificationRerunResult, error) {
	collaborators := commandDependenciesForContext(ctx).newEngineCollaborators()
	engine, err := daemon.NewEngine(daemon.Dependencies{
		PhaseRecord: phaserecord.New(workflow.loaded.HomeDir, commandDependenciesForContext(ctx).phaseNow),
		Runner:      collaborators.runner, Verifier: collaborators.verifier, Committer: collaborators.committer,
		Pusher: collaborators.pusher, Source: collaborators.source, Runs: workflow.store,
		Worktree: collaborators.worktree, PriorChanges: collaborators.priorChanges,
		Sink: workflow.store.JournalSink(), Progress: workflow.log, HomeDir: workflow.loaded.HomeDir,
		VerificationCores: verificationCoreBudget(ctx, workflow.loaded.Config).Cores,
	})
	if err != nil {
		return delivery.VerificationRerunResult{}, err
	}
	result, err := engine.RerunTaskVerification(ctx, runID, taskID)
	if flushErr := workflow.store.FlushJournal(context.WithoutCancel(ctx)); flushErr != nil {
		return delivery.VerificationRerunResult{}, errors.Join(err, fmt.Errorf("flush rerun evidence: %w", flushErr))
	}
	return delivery.VerificationRerunResult{Passed: result.Verdict == "passed", Environment: result.Environment}, err
}

// hasPassedVerificationRerun admits a Failed Run only when its current Task
// settlement and latest verification verdict prove a successful owner rerun.
func (workflow *commandDeliveryWorkflow) hasPassedVerificationRerun(ctx context.Context, runID string) (bool, error) {
	events, err := workflow.store.RunEventsOfKinds(ctx, runID, runevent.KindDaemonTask, runevent.KindDaemonVerification)
	if err != nil {
		return false, err
	}
	settled := map[string]string{}
	verdicts := map[string]deliveryVerificationEvidence{}
	for _, event := range events {
		var p deliveryVerificationEvidence
		if err := json.Unmarshal(event.Event.Payload, &p); err != nil {
			return false, err
		}
		if p.Task == "" {
			p.Task = event.Event.ReviewIssue
		}
		if event.Event.Kind == runevent.KindDaemonTask && p.Phase == "settled" {
			settled[p.Task] = p.Status
		}
		if event.Event.Kind == runevent.KindDaemonVerification && p.Phase == "verdict" {
			verdicts[p.Task] = p
		}
	}
	for task, verdict := range verdicts {
		if verdict.Rerun && verdict.Verdict == "passed" && settled[task] == "completed" {
			return true, nil
		}
	}
	return false, nil
}
