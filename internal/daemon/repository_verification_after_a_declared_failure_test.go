package daemon

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestADeclaredFailureStillRunsTheRepositoryVerification(t *testing.T) {
	t.Parallel()
	fixture, plan, runner, verifier, committer := settlementRepositoryFixture(t, []string{"declared check"})
	verifier.script = []error{errors.New("exit status 1"), errors.New("exit status 2"), nil, nil}
	result, err := fixture.engine(t, runner, verifier, committer, fixture.worktree).TaskCycle(context.Background(), plan)
	if err != nil || result.Completed != 1 || len(runner.requests) != 2 {
		t.Fatalf("result=%+v err=%v requests=%d", result, err, len(runner.requests))
	}
	want := []string{"declared check", settlementRepositoryCommand, "declared check", settlementRepositoryCommand}
	if !reflect.DeepEqual(verifier.commands, want) {
		t.Fatalf("commands=%v", verifier.commands)
	}
	for _, fragment := range []string{"Failed command: declared check\nOrigin: declared Verification", "Failed command: " + settlementRepositoryCommand + "\nOrigin: repository Verification"} {
		if !strings.Contains(runner.requests[1].Prompt, fragment) {
			t.Fatalf("prompt missing %q: %s", fragment, runner.requests[1].Prompt)
		}
	}
}

func TestATemporaryDeclaredFailureSkipsTheRepositoryVerification(t *testing.T) {
	t.Parallel()
	fixture, plan, runner, verifier, committer := settlementRepositoryFixture(t, []string{"declared check"})
	verifier.script = []error{&TemporaryVerificationFailureError{CommandFailure: &VerificationCommandError{Command: "declared check", Err: errors.New("exit status 75")}}, nil, nil}
	result, err := fixture.engine(t, runner, verifier, committer, fixture.worktree).TaskCycle(context.Background(), plan)
	if err != nil || result.Completed != 1 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if !reflect.DeepEqual(verifier.commands, []string{"declared check", "declared check", settlementRepositoryCommand}) {
		t.Fatalf("commands=%v", verifier.commands)
	}
	if len(runner.requests) != 1 {
		t.Fatalf("requests=%d", len(runner.requests))
	}
}
