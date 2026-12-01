// Boundary: public deliver start, disposable Git repositories and the real queue store.
// Machine readiness and detached owner launch are injected; no network is used.
package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	roundconfig "roundfix/internal/config"
	"roundfix/internal/spec"
	"roundfix/internal/store"
)

func TestDeliverStartRefusesASpecTheStrictCheckRefuses(t *testing.T) {
	t.Parallel()
	home, repo := newDeliverStartSpecCheckWorkspace(t, false, false)
	updateCommandDependenciesForTest(t, func(deps *commandDependencies) {
		deps.deliveryReadiness = func(context.Context, roundconfig.Loaded) []CheckResult { t.Fatal("readiness reached"); return nil }
		deps.startDeliveryOwner = func(context.Context, roundconfig.Loaded, commandEnvironment, io.Writer, io.Writer) int {
			t.Fatal("owner reached")
			return exitOK
		}
	})
	var out, diag bytes.Buffer
	code := runCLI(t, []string{"deliver", "start", implementTestSlug}, &out, &diag)
	want := "Preflight failed\n\nReason:\n  Delivery Queue contains Specs that spec check refuses:\n  " + implementTestSlug + ": SC-TRANSCRIPT-UNGATED\nRun 'roundfix spec check " + implementTestSlug + " --strict' to see each finding\n\nNo side effects:\n  Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.\n\nUsage:\n  Run 'roundfix deliver start --help' for usage.\n"
	if code != 2 || out.String() != "" || diag.String() != want {
		t.Fatalf("exit=%d stdout=%q stderr=%q; want stderr=%q", code, out.String(), diag.String(), want)
	}
	if _, err := os.Stat(store.DatabasePath(home)); !os.IsNotExist(err) {
		t.Fatalf("refusal created Run Database: %v", err)
	}
	db, err := store.Open(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if queue, found, err := db.DeliveryQueue(context.Background(), repo); err != nil || found {
		t.Fatalf("queue=%+v found=%v err=%v", queue, found, err)
	}
}

func TestDeliverStartLeavesASpecThatRequiresAnEarlierOneToRevalidation(t *testing.T) {
	t.Parallel()
	home, repo := newDeliverStartSpecCheckWorkspace(t, false, true)
	var out, diag bytes.Buffer
	if code := runCLI(t, []string{"deliver", "start", implementTestSlug, deliverPlanSecondSlug}, &out, &diag); code != exitOK || diag.Len() != 0 {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), diag.String())
	}
	queue := openDeliveryQueueForCLI(t, home, repo)
	if len(queue.Items) != 2 || queue.Items[0].SpecSlug != implementTestSlug || queue.Items[1].SpecSlug != deliverPlanSecondSlug {
		t.Fatalf("queue=%+v", queue)
	}
}

func TestDeliverStartQueuesASpecTheStrictCheckAccepts(t *testing.T) {
	t.Parallel()
	home, repo := newDeliverStartSpecCheckWorkspace(t, true, false)
	var out, diag bytes.Buffer
	if code := runCLI(t, []string{"deliver", "start", implementTestSlug}, &out, &diag); code != exitOK || diag.Len() != 0 {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), diag.String())
	}
	queue := openDeliveryQueueForCLI(t, home, repo)
	if len(queue.Items) != 1 || queue.Items[0].SpecSlug != implementTestSlug {
		t.Fatalf("queue=%+v", queue)
	}
}

func newDeliverStartSpecCheckWorkspace(t *testing.T, gated, dependent bool) (string, string) {
	t.Helper()
	fixtures := []deliverPlanFixtureSpec{{slug: implementTestSlug, operations: allDeliveryOperations}}
	slug := implementTestSlug
	if dependent {
		fixtures = append(fixtures, deliverPlanFixtureSpec{slug: deliverPlanSecondSlug, operations: allDeliveryOperations})
		slug = deliverPlanSecondSlug
	}
	home, repo := newDeliverPlanWorkspace(t, fixtures...)
	writeImplementSpec(t, repo, slug, []implementSeed{{id: "task_01"}, {id: "qa", taskType: string(spec.TaskTypeQA), needs: []string{"task_01"}}})
	root := filepath.Join(repo, "docs", "specs", slug)
	mustWrite(t, filepath.Join(root, "_authorization.md"), implementFixtureAuthorization(slug, allDeliveryOperations...))
	mustWrite(t, filepath.Join(root, "_techspec.md"), "# TechSpec\n\n"+implementFixtureConstraints+"\n## API Contracts\n\nNone. The fixture declares only a command transcript.\n\n## Absence Evidence\n\nNone. The fixture makes no absence claim.\n\n## Coverage Map\n\nDeviations from the PRD: None.\n\n## Surface Transcripts\n\n1. Surface Transcript: fixture output\n\n```transcript\n$ roundfix example\nstdout:\nhello\nstderr:\nexit: 0\n```\n")
	task := filepath.Join(root, "task_01.md")
	mustWrite(t, task, mustRead(t, task)+"\n## Requirements\n\n1. MUST implement Surface Transcript 1.\n\n## References\n\n- `_techspec.md` → Surface Transcript 1\n\n## Consumers\n\nNone. This fixture changes no shared contract.\n")
	requirement := "1. MUST reproduce the command output."
	if gated {
		requirement = "1. MUST reproduce Surface Transcript 1."
	}
	qa := filepath.Join(root, "qa.md")
	mustWrite(t, qa, mustRead(t, qa)+"\n## Requirements\n\n"+requirement+"\n")
	if dependent {
		manifest := filepath.Join(root, "_tasks.md")
		mustWrite(t, manifest, strings.Replace(mustRead(t, manifest), "schema:", "requires: ["+implementTestSlug+"]\nschema:", 1))
	}
	gitImplement(t, repo, "add", "-A")
	gitImplement(t, repo, "commit", "-m", "seed strict Spec check fixture")
	updateCommandDependenciesForTest(t, func(deps *commandDependencies) {
		deps.deliveryReadiness = readyDeliveryReadiness
		deps.startDeliveryOwner = func(context.Context, roundconfig.Loaded, commandEnvironment, io.Writer, io.Writer) int { return exitOK }
	})
	return home, repo
}
