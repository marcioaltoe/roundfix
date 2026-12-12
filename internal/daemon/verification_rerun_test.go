package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"roundfix/internal/gittest"
	"roundfix/internal/runevent"
	"roundfix/internal/spec"
	"roundfix/internal/speccheck"
	"roundfix/internal/store"
)

func TestSettledFailedTaskRecordsTheVerificationFailureKind(t *testing.T) {
	t.Parallel()
	fixture := newTaskCycleFixture(t, []taskSpecSeed{{id: "task_01", verification: []string{"verify task"}}})
	runner := &taskFakeRunner{calls: fixture.calls, gitRoot: fixture.gitRoot}
	verifier := &taskFakeVerifier{calls: fixture.calls, temporaryOnCall: map[int]bool{1: true, 2: true}}
	engine := fixture.engine(t, runner, verifier, &engineFakeCommitter{calls: fixture.calls}, fixture.worktree)
	result, err := engine.TaskCycle(t.Context(), fixture.plan())
	if err != nil || result.Failed != 1 {
		t.Fatalf("cycle = %+v, %v", result, err)
	}
	events := taskEventsOfKind(fixture.sink, runevent.KindDaemonTask)
	found := false
	for _, event := range events {
		payload := eventPayloadMap(t, event)
		if payload["phase"] == "settled" {
			found = true
			if payload["failure_kind"] != "verification" {
				t.Fatalf("settlement: %s", event.Payload)
			}
		}
	}
	if !found {
		t.Fatal("missing settlement")
	}
	for _, status := range []spec.Status{spec.StatusFailed, spec.StatusCompleted} {
		fixture.sink.events = nil
		if err := engine.settleTask(t.Context(), fixture.plan(), fixture.graph.Tasks[0], 1, status, "agent failure"); err != nil {
			t.Fatal(err)
		}
		payload := eventPayloadMap(t, singleEventOfKind(t, fixture.sink, runevent.KindDaemonTask))
		if _, exists := payload["failure_kind"]; exists {
			t.Fatalf("unexpected kind: %v", payload)
		}
	}
}

func rerunFixture(t *testing.T, extra ...taskSpecSeed) (*taskCycleFixture, *Engine, *taskFakeRunner, *taskFakeVerifier, *engineFakeCommitter) {
	t.Helper()
	home := t.TempDir()
	base := []taskSpecSeed{{id: "task_01", status: "failed", verification: []string{"verify task"}}}
	fixture := newTaskCycleFixture(t, base)
	for _, seed := range extra {
		if seed.taskType == string(spec.TaskTypeQA) {
			writeSpecDirAtRootForTestWithQA(t, fixture.specsRoot, taskCycleSlug, append(base, extra...), qaDeclarationForTest{taskID: seed.id})
			commitTaskFixtureSource(t, fixture.gitRoot, "declare the QA gate")
		}
	}
	// A diagnostic is read only through a path without symbolic links.
	if err := os.MkdirAll(fixture.artifactDir, 0o755); err != nil {
		t.Fatal(err)
	}
	artifactDir, err := filepath.EvalSymlinks(fixture.artifactDir)
	if err != nil {
		t.Fatal(err)
	}
	fixture.artifactDir = artifactDir
	// Persist the same kept Run metadata that the owner reads after a Run ends.
	if _, err := fixture.store.SetRunWorkDir(t.Context(), fixture.run.ID, fixture.gitRoot); err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.store.CompleteRun(t.Context(), fixture.run.ID, store.StateUnresolved); err != nil {
		t.Fatal(err)
	}
	// ArtifactDir is immutable metadata set at creation; use another kept Run.
	runHead := strings.TrimSpace(gittest.Run(t, fixture.gitRoot, "rev-parse", "HEAD"))
	run, err := fixture.store.CreateRun(t.Context(), store.CreateRunRequest{Kind: store.KindImplement, GitRoot: fixture.gitRoot, LocalBranch: "rerun", SpecSlug: taskCycleSlug, WorkDir: fixture.gitRoot, ArtifactDir: fixture.artifactDir, HeadSHA: runHead})
	if err != nil {
		t.Fatal(err)
	}
	fixture.run = run
	if _, err := fixture.store.CompleteRun(t.Context(), run.ID, store.StateUnresolved); err != nil {
		t.Fatal(err)
	}
	mustWriteForTest(t, filepath.Join(fixture.gitRoot, "kept.go"), "package kept\n")
	runner := &taskFakeRunner{calls: fixture.calls, gitRoot: fixture.gitRoot}
	verifier := &taskFakeVerifier{calls: fixture.calls}
	committer := &engineFakeCommitter{calls: fixture.calls, afterCommit: func(ctx context.Context, request CommitRequest) error {
		gittest.Run(t, request.WorkDir, append([]string{"add", "--"}, request.Paths...)...)
		gittest.Run(t, request.WorkDir, "commit", "-qm", request.Message)
		return nil
	}}
	worktree := &engineFakeWorktree{snapshots: [][]string{{"kept.go"}}}
	engine := fixture.engine(t, runner, verifier, committer, worktree)
	engine.deps.HomeDir = home
	payload, _ := json.Marshal(map[string]any{"attempt": 2})
	if _, err := fixture.store.AppendRunEvents(t.Context(), []runevent.RunEvent{{RunID: run.ID, Kind: runevent.KindDaemonVerification, ReviewIssue: "task_01", Source: runevent.SourceDaemon, Time: taskCycleNowForTest(), Payload: payload}}); err != nil {
		t.Fatal(err)
	}
	return fixture, engine, runner, verifier, committer
}

func TestVerificationRerunSettlesAPassWithoutAnAgentPrompt(t *testing.T) {
	t.Parallel()
	fixture, engine, runner, verifier, committer := rerunFixture(t)
	result, err := engine.RerunTaskVerification(t.Context(), fixture.run.ID, "task_01")
	if err != nil {
		t.Fatal(err)
	}
	if result.Verdict != "passed" || result.Commit == "" || len(runner.prompts) != 0 {
		t.Fatalf("result=%+v prompts=%d", result, len(runner.prompts))
	}
	if !slices.Equal(verifier.commands, []string{"verify task", "make verify"}) {
		t.Fatalf("commands=%q", verifier.commands)
	}
	if len(committer.paths) != 1 || !slices.Contains(committer.paths[0], "kept.go") {
		t.Fatalf("commit paths=%q", committer.paths)
	}
	for _, event := range taskEventsOfKind(fixture.sink, runevent.KindDaemonVerification) {
		payload := eventPayloadMap(t, event)
		if payload["rerun"] != true || payload["attempt"] != float64(3) {
			t.Fatalf("event=%s", event.Payload)
		}
	}
	run, _, err := fixture.store.Run(t.Context(), fixture.run.ID)
	if err != nil || run.State != store.StateUnresolved {
		t.Fatalf("Run changed: %+v %v", run, err)
	}
	if got := gittest.Run(t, fixture.gitRoot, "show", result.Commit+":kept.go"); got != "package kept\n" {
		t.Fatalf("kept work=%q", got)
	}
}

func TestVerificationRerunReportsAnEnvironmentFailureAgain(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, repositoryDiagnostic string
		environment                bool
	}{
		{"environment again", "", true},
		{"every command environment", "database is locked", true},
		{"mixed failures", "undefined: broken", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture, engine, runner, verifier, committer := rerunFixture(t)
			verifier.script = []error{errors.New("exit status 1")}
			verifier.outputByCall = map[int]string{1: "no space left on device"}
			if test.repositoryDiagnostic != "" {
				verifier.script = append(verifier.script, errors.New("exit status 1"))
				verifier.outputByCall[2] = test.repositoryDiagnostic
			}
			result, err := engine.RerunTaskVerification(t.Context(), fixture.run.ID, "task_01")
			if err != nil || result.Verdict != "failed" || result.Environment != test.environment || result.Commit != "" {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if len(runner.prompts) != 0 || len(committer.messages) != 0 {
				t.Fatalf("Agent or commit started: %q", *fixture.calls)
			}
		})
	}
}

func TestVerificationRerunNeverStartsTheAgentOrTheRepair(t *testing.T) {
	t.Parallel()
	for _, temporary := range []bool{false, true} {
		t.Run(map[bool]string{false: "work failure", true: "temporary failure"}[temporary], func(t *testing.T) {
			fixture, engine, runner, verifier, _ := rerunFixture(t)
			if temporary {
				verifier.temporaryOnCall = map[int]bool{1: true}
			} else {
				verifier.script = []error{errors.New("exit status 1")}
				verifier.outputByCall = map[int]string{1: "undefined: broken"}
			}
			result, err := engine.RerunTaskVerification(t.Context(), fixture.run.ID, "task_01")
			if err != nil || result.Verdict != "failed" || result.Environment != temporary {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if len(runner.prompts) != 0 || slices.Contains(*fixture.calls, "agent") || len(verifier.commands) != map[bool]int{false: 2, true: 1}[temporary] {
				t.Fatalf("unexpected turns or retries: %q commands=%q", *fixture.calls, verifier.commands)
			}
		})
	}
}

type heldRerunVerifier struct {
	delegate Verifier
	started  chan struct{}
	resume   chan struct{}
	once     sync.Once
}

func (v *heldRerunVerifier) Verify(ctx context.Context, request VerifyRequest) (VerifyResult, error) {
	v.once.Do(func() {
		close(v.started)
		select {
		case <-v.resume:
		case <-ctx.Done():
		}
	})
	return v.delegate.Verify(ctx, request)
}

func TestVerificationRerunWaitsForTheMachineVerificationCapacity(t *testing.T) {
	t.Parallel()
	fixture, engine, runner, _, _ := rerunFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	verifier := &heldRerunVerifier{delegate: engine.deps.Verifier, started: make(chan struct{}), resume: make(chan struct{})}
	engine.deps.Verifier = verifier
	lease, err := store.AcquireMachineVerification(ctx, engine.deps.HomeDir, store.MachineVerificationHolder{RunID: "holder"}, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lease.Release() }()
	done := make(chan struct{})
	var result VerificationRerunResult
	var rerunErr error
	go func() {
		defer close(done)
		result, rerunErr = engine.RerunTaskVerification(ctx, fixture.run.ID, "task_01")
	}()
	defer func() { cancel(); <-done }()
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		view, err := store.ReadMachineVerification(ctx, engine.deps.HomeDir)
		if err != nil {
			t.Fatal(err)
		}
		waiting := false
		for _, entry := range view.Entries {
			if entry.Holder.RunID == fixture.run.ID && entry.State == "waiting" {
				waiting = true
			}
		}
		if waiting {
			break
		}
		select {
		case <-done:
			t.Fatalf("rerun ended while held: %+v %v", result, rerunErr)
		case <-deadline.C:
			t.Fatal("rerun never queued")
		case <-ticker.C:
		}
	}
	select {
	case <-done:
		t.Fatal("rerun ended while capacity held")
	default:
	}
	// A later arrival must remain behind the rerun when the holder releases.
	queued := make(chan struct{})
	later := make(chan error, 1)
	acquired := make(chan struct{})
	go func() {
		var once sync.Once
		next, err := store.AcquireMachineVerification(ctx, engine.deps.HomeDir, store.MachineVerificationHolder{RunID: "later"}, 1, func(store.MachineVerificationWait) { once.Do(func() { close(queued) }) })
		if err == nil {
			close(acquired)
			err = next.Release()
		}
		later <- err
	}()
	defer func() { cancel(); <-later }()
	select {
	case <-queued:
	case <-deadline.C:
		t.Fatal("later arrival never queued")
	}
	if err := lease.Release(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-verifier.started:
	case <-deadline.C:
		t.Fatal("rerun did not take first place")
	}
	select {
	case <-acquired:
		t.Fatal("later arrival overtook the rerun")
	default:
	}
	close(verifier.resume)
	select {
	case <-done:
	case <-deadline.C:
		t.Fatal("rerun did not resume")
	}
	if rerunErr != nil || result.Verdict != "passed" || len(runner.prompts) != 0 {
		t.Fatalf("result=%+v err=%v", result, rerunErr)
	}
}

func TestVerificationRerunRefusesKeptWorkThatHoldsOnlyTheTaskFile(t *testing.T) {
	t.Parallel()
	fixture, engine, runner, verifier, committer := rerunFixture(t)
	// The Task's edits stayed in its Task Worktree, so the Run Worktree holds none of them.
	if err := os.Remove(filepath.Join(fixture.gitRoot, "kept.go")); err != nil {
		t.Fatal(err)
	}
	engine.deps.Worktree = &engineFakeWorktree{snapshots: [][]string{{filepath.ToSlash(taskFileRel(taskCycleSlug, "task_01"))}}}
	head := gittest.Run(t, fixture.gitRoot, "rev-parse", "HEAD")
	result, err := engine.RerunTaskVerification(t.Context(), fixture.run.ID, "task_01")
	if err != nil || result != (VerificationRerunResult{}) {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if len(runner.prompts) != 0 || len(committer.messages) != 0 || len(verifier.commands) == 0 {
		t.Fatalf("prompts=%d commits=%q commands=%q", len(runner.prompts), committer.messages, verifier.commands)
	}
	if got := gittest.Run(t, fixture.gitRoot, "rev-parse", "HEAD"); got != head {
		t.Fatalf("HEAD moved: %s -> %s", head, got)
	}
	if got := taskStatusOnDisk(t, fixture.gitRoot, "task_01"); got != "failed" {
		t.Fatalf("status = %q", got)
	}
}

func TestVerificationRerunRunsTheSettlementChecksOfASpecWithAQAGate(t *testing.T) {
	t.Parallel()
	qaGate := taskSpecSeed{id: "task_02", taskType: string(spec.TaskTypeQA), needs: []string{"task_01"}}
	// The first read is the baseline of the committed head; later reads see the kept work.
	present := func(int) ([]speccheck.Finding, error) { return []speccheck.Finding{taskConsistencyFinding()}, nil }
	introduced := func(call int) ([]speccheck.Finding, error) {
		if call == 1 {
			return nil, nil
		}
		return []speccheck.Finding{taskConsistencyFinding()}, nil
	}
	clean := func(int) ([]speccheck.Finding, error) { return nil, nil }
	for _, test := range []struct {
		name        string
		seeds       []taskSpecSeed
		read        func(int) ([]speccheck.Finding, error)
		environment bool
		verdict     string
		reads       int
	}{
		{"no QA gate", nil, present, false, "passed", 0},
		{"clean Spec", []taskSpecSeed{qaGate}, clean, false, "passed", 2},
		{"finding present before the Agent turn", []taskSpecSeed{qaGate}, present, false, "passed", 2},
		{"finding the kept work introduced", []taskSpecSeed{qaGate}, introduced, false, "failed", 2},
		{"introduced finding beside an environment failure", []taskSpecSeed{qaGate}, introduced, true, "failed", 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fixture, engine, runner, verifier, committer := rerunFixture(t, test.seeds...)
			checker := &specConsistencyChecker{read: test.read}
			engine.deps.SettlementChecker = checker
			if test.environment {
				verifier.script = []error{errors.New("exit status 1")}
				verifier.outputByCall = map[int]string{1: "no space left on device"}
			}
			result, err := engine.RerunTaskVerification(t.Context(), fixture.run.ID, "task_01")
			if err != nil || result.Verdict != test.verdict || result.Environment {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if checker.calls != test.reads {
				t.Fatalf("Spec Consistency reads=%d, want %d", checker.calls, test.reads)
			}
			if len(runner.prompts) != 0 || (len(committer.messages) != 0) != (test.verdict == "passed") {
				t.Fatalf("prompts=%d commits=%q", len(runner.prompts), committer.messages)
			}
			want := "failed"
			if test.verdict == "passed" {
				want = "completed"
			}
			if got := taskStatusOnDisk(t, fixture.gitRoot, "task_01"); got != want {
				t.Fatalf("status = %q, want %q", got, want)
			}
		})
	}
}

type revisionAuditChecker struct {
	revisions []string
}

func (*revisionAuditChecker) RefusingFindings(string, string, string) ([]speccheck.Finding, error) {
	return nil, nil
}

func (c *revisionAuditChecker) AuditCommit(_ context.Context, request speccheck.MechanicalRequest, commit speccheck.ProspectiveTaskCommit) ([]speccheck.MechanicalFinding, error) {
	c.revisions = append(c.revisions, request.DeliveryTargetRevision)
	if strings.TrimSpace(request.DeliveryTargetRevision) == "" {
		return []speccheck.MechanicalFinding{{Code: speccheck.CodeMechanicalAuthPaths, Detail: "no delivery target revision", File: "grant.md", Line: 1, Fix: "set the Run head"}}, nil
	}
	return nil, nil
}

func TestVerificationRerunAuditsAGovernedPathAgainstTheRunsDeliveryTarget(t *testing.T) {
	t.Parallel()
	fixture, engine, runner, _, committer := rerunFixture(t, taskSpecSeed{id: "task_02", taskType: string(spec.TaskTypeQA), needs: []string{"task_01"}})
	checker := &revisionAuditChecker{}
	engine.deps.SettlementChecker = checker
	mustWriteForTest(t, filepath.Join(fixture.gitRoot, "Makefile"), "changed\n")
	engine.deps.Worktree = &engineFakeWorktree{snapshots: [][]string{{"Makefile", "kept.go"}}}
	result, err := engine.RerunTaskVerification(t.Context(), fixture.run.ID, "task_01")
	if err != nil || result.Verdict != "passed" || len(runner.prompts) != 0 {
		t.Fatalf("result=%+v err=%v revisions=%q", result, err, checker.revisions)
	}
	if len(checker.revisions) != 1 || checker.revisions[0] == "" {
		t.Fatalf("audited revisions = %q", checker.revisions)
	}
	if len(committer.paths) != 1 || !slices.Contains(committer.paths[0], "Makefile") {
		t.Fatalf("commit paths = %q", committer.paths)
	}
}

func TestAFailedTaskRecordsWhetherItKeptWork(t *testing.T) {
	t.Parallel()
	for _, kept := range []bool{false, true} {
		t.Run(map[bool]string{false: "no work", true: "kept work"}[kept], func(t *testing.T) {
			t.Parallel()
			fixture := newTaskCycleFixture(t, []taskSpecSeed{{id: "task_01", verification: []string{"verify task"}}})
			runner := &taskFakeRunner{calls: fixture.calls, gitRoot: fixture.gitRoot}
			verifier := &taskFakeVerifier{calls: fixture.calls, temporaryOnCall: map[int]bool{1: true, 2: true}}
			after := []string{filepath.ToSlash(taskFileRel(taskCycleSlug, "task_01"))}
			if kept {
				after = append(after, "kept.go")
			}
			worktree := &engineFakeWorktree{snapshots: [][]string{nil, after}}
			engine := fixture.engine(t, runner, verifier, &engineFakeCommitter{calls: fixture.calls}, worktree)
			if result, err := engine.TaskCycle(t.Context(), fixture.plan()); err != nil || result.Failed != 1 {
				t.Fatalf("cycle = %+v, %v", result, err)
			}
			for _, event := range taskEventsOfKind(fixture.sink, runevent.KindDaemonTask) {
				if payload := eventPayloadMap(t, event); payload["phase"] == "settled" {
					if payload["kept_work"] != kept {
						t.Fatalf("settlement: %s", event.Payload)
					}
					return
				}
			}
			t.Fatal("missing settlement")
		})
	}
}

func TestPreWorkProbeFailureRecordsNoKeptWork(t *testing.T) {
	t.Parallel()
	f := newTaskCycleFixture(t, []taskSpecSeed{{id: "task_01", verification: []string{"gate already passes"}}})
	runner := &taskFakeRunner{calls: f.calls, gitRoot: f.gitRoot}
	engine := f.engine(t, runner, &characterizationVerdictVerifier{calls: f.calls}, &engineFakeCommitter{calls: f.calls}, f.worktree)
	if result, err := engine.TaskCycle(t.Context(), f.plan()); err != nil || result.Failed != 1 || len(runner.prompts) != 0 {
		t.Fatalf("cycle = %+v, %v, prompts=%d", result, err, len(runner.prompts))
	}
	for _, event := range taskEventsOfKind(f.sink, runevent.KindDaemonTask) {
		if payload := eventPayloadMap(t, event); payload["phase"] == "settled" {
			if payload["kept_work"] != false {
				t.Fatalf("settlement: %s", event.Payload)
			}
			return
		}
	}
	t.Fatal("missing settlement")
}

func TestVerificationRerunIsolatesSharedWorktreeFailures(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"only status", "same path edited", "foreign file staged"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			f, engine, _, verifier, committer := rerunFixture(t)
			writeSpecDirAtRootForTest(t, f.specsRoot, taskCycleSlug, []taskSpecSeed{
				{id: "task_01", status: "failed", verification: []string{"verify task"}},
				{id: "task_02", verification: []string{"verify second"}},
			})
			gittest.Run(t, f.gitRoot, "add", "docs")
			gittest.Run(t, f.gitRoot, "commit", "-qm", "declare second Task")
			second := filepath.ToSlash(taskFileRel(taskCycleSlug, "task_02"))
			if err := spec.SetStatus(filepath.Join(f.gitRoot, second), spec.StatusFailed); err != nil {
				t.Fatal(err)
			}
			engine.deps.Worktree = GitWorktreeSnapshotter{}
			// Produce the first settlement through an actual failed Verification.
			first := newTaskCycleFixture(t, []taskSpecSeed{{id: "task_01", verification: []string{"verify task"}}})
			runner := &taskFakeRunner{calls: first.calls, gitRoot: first.gitRoot, afterTask: func(string) {
				mustWriteForTest(t, filepath.Join(first.gitRoot, "kept.go"), "package kept\n")
			}}
			failed := first.engine(t, runner, &taskFakeVerifier{calls: first.calls, temporaryOnCall: map[int]bool{1: true, 2: true}}, &engineFakeCommitter{calls: first.calls}, GitWorktreeSnapshotter{})
			if got, err := failed.TaskCycle(t.Context(), first.plan()); err != nil || got.Failed != 1 {
				t.Fatalf("cycle=%+v error=%v", got, err)
			}
			for _, event := range taskEventsOfKind(first.sink, runevent.KindDaemonTask) {
				if eventPayloadMap(t, event)["phase"] == "settled" {
					event.RunID = f.run.ID
					if _, err := f.store.AppendRunEvents(t.Context(), []runevent.RunEvent{event}); err != nil {
						t.Fatal(err)
					}
				}
			}
			switch scenario {
			case "same path edited":
				mustWriteForTest(t, filepath.Join(f.gitRoot, "kept.go"), "package changed\n")
			case "foreign file staged":
				gittest.Run(t, f.gitRoot, "add", second)
			}
			got, err := engine.RerunTaskVerification(t.Context(), f.run.ID, "task_01")
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "only status" {
				if got.Verdict != "passed" || strings.TrimSpace(gittest.Run(t, f.gitRoot, "diff", "HEAD", "--", second)) == "" {
					t.Fatalf("result=%+v paths=%q", got, committer.paths)
				}
			} else if got.Verdict != "" || len(committer.messages) > 0 || (scenario == "same path edited" && len(verifier.commands) > 0) {
				t.Fatalf("unproved work was rerun: %+v paths=%q commands=%q", got, committer.paths, verifier.commands)
			}
		})
	}
}
