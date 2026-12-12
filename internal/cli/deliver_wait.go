package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"roundfix/internal/delivery"
	"roundfix/internal/store"
)

const deliverWaitSchema = "roundfix-deliver-wait/v1"
const queueWaitPollInterval = 2 * time.Second

type deliverWaitEvent struct {
	Item      string                 `json:"item"`
	Kind      delivery.WaitEventKind `json:"kind"`
	ParkClass delivery.ParkClass     `json:"park_class"`
	Detail    string                 `json:"detail"`
	Next      string                 `json:"next"`
}
type deliverWaitItem struct {
	Item    string              `json:"item"`
	Stage   store.DeliveryStage `json:"stage"`
	Blocker string              `json:"blocker"`
}
type deliverWaitReport struct {
	Schema string             `json:"schema"`
	Queue  string             `json:"queue"`
	Events []deliverWaitEvent `json:"events"`
	Items  []deliverWaitItem  `json:"items"`
}

func runDeliverWait(ctx context.Context, args []string, stdout, stderr io.Writer, environment commandEnvironment) int {
	fs := flagSet("deliver wait")
	jsonForm := fs.Bool("json", false, "Print JSON")
	if err := fs.Parse(args); err != nil {
		return printDeliverFailure("wait", err, stderr)
	}
	if len(fs.Args()) != 0 {
		return printDeliverFailure("wait", validationError{message: "wait takes no arguments"}, stderr)
	}
	err := waitDeliveryQueue(ctx, *jsonForm, stdout, environment)
	if err == nil {
		return exitOK
	}
	if isStopRequest(ctx, err) {
		return exitSIGINT
	}
	fmt.Fprintf(stderr, "roundfix: deliver wait: %v\n", err)
	return exitRunFailed
}

func queueWaitPath(home, repo string) string {
	key := sha256.Sum256([]byte(filepath.Clean(repo)))
	return filepath.Join(home, ".roundfix", "queue-wait", fmt.Sprintf("%x.json", key))
}

func waitDeliveryQueue(ctx context.Context, jsonForm bool, stdout io.Writer, environment commandEnvironment) error {
	loaded, _, err := loadDeliveryCommand(ctx, environment, io.Discard)
	if err != nil {
		return err
	}
	reader, err := store.OpenReader(ctx, loaded.HomeDir)
	if errors.Is(err, os.ErrNotExist) {
		report := deliverWaitReport{Schema: deliverWaitSchema, Queue: "none", Events: []deliverWaitEvent{}, Items: []deliverWaitItem{}}
		if jsonForm {
			return json.NewEncoder(stdout).Encode(report)
		}
		_, err := io.WriteString(stdout, "Queue: none\n")
		return err
	}
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	path := queueWaitPath(loaded.HomeDir, loaded.GitRoot)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	lastVersion := int64(-1)
	var queue store.DeliveryQueue
	var decisions []delivery.DecisionLine
	var found bool
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := acquireQueueWaitLock(ctx, lock); err != nil {
			return err
		}
		returned, err := func() (bool, error) {
			defer func() { _ = releaseQueueWaitLock(lock) }()
			version, err := reader.DataVersion(ctx)
			if err != nil {
				return false, err
			}
			if version != lastVersion {
				queue, found, err = reader.DeliveryQueue(ctx, loaded.GitRoot)
				if err != nil {
					return false, err
				}
				decisions, err = deliveryWaitDecisionLines(ctx, reader, loaded.GitRoot, queue)
				if err != nil {
					return false, err
				}
				lastVersion = version
			}
			var previous delivery.WaitSnapshot
			content, err := os.ReadFile(path)
			if err == nil {
				err = json.Unmarshal(content, &previous)
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return false, fmt.Errorf("read Queue Wait state: %w", err)
			}
			err = nil // An absent snapshot starts with no reported events.
			events, next := delivery.DiffQueueWait(previous, queue, decisions)
			state := "live"
			if !found {
				state = "none"
			} else {
				ended := true
				for _, item := range queue.Items {
					if item.Stage != store.DeliveryStageMerged && item.Stage != store.DeliveryStageParked {
						ended = false
					}
				}
				var diagnostic bytes.Buffer
				_, live := deliveryOwnerLine(ctx, queue, commandDependenciesForContext(ctx).ownerProcesses, &diagnostic)
				if diagnostic.Len() != 0 {
					return false, errors.New(diagnostic.String())
				}
				if ended {
					state = "ended"
				} else if !live {
					state = "owner-gone"
				}
			}
			if len(events) == 0 && state == "live" {
				return false, nil
			}
			report := deliverWaitReport{Schema: deliverWaitSchema, Queue: state, Events: []deliverWaitEvent{}, Items: []deliverWaitItem{}}
			for _, event := range events {
				report.Events = append(report.Events, deliverWaitEvent{event.Item, event.Kind, event.ParkClass, event.Detail, event.Next})
			}
			for _, item := range queue.Items {
				if item.Stage != store.DeliveryStageMerged {
					report.Items = append(report.Items, deliverWaitItem{item.SpecSlug, item.Stage, item.Blocker})
				}
			}
			var output bytes.Buffer
			if jsonForm {
				err = json.NewEncoder(&output).Encode(report)
			} else {
				renderDeliverWait(&output, report)
			}
			if err != nil {
				return false, err
			}
			if err := ctx.Err(); err != nil {
				return false, err
			}
			n, err := stdout.Write(output.Bytes())
			if err != nil {
				return false, err
			}
			if n != output.Len() {
				return false, io.ErrShortWrite
			}
			if !found {
				return true, nil
			}
			return true, writeQueueWaitSnapshot(path, next)
		}()
		if err != nil || returned {
			return err
		}
		// Follow mode's dependency sleeps for 250ms; eight ticks give the
		// Queue Wait its two-second cadence while preserving cancellation.
		for range queueWaitPollInterval / attachPollInterval {
			if err := commandDependenciesForContext(ctx).attachSleep(ctx); err != nil {
				return err
			}
		}
	}
}

func writeQueueWaitSnapshot(path string, snapshot delivery.WaitSnapshot) error {
	content, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), "queue-wait.*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, writeErr := file.Write(content)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

func renderDeliverWait(out io.Writer, report deliverWaitReport) {
	for _, event := range report.Events {
		switch event.Kind {
		case "parked":
			fmt.Fprintf(out, "Event: %s parked %s: %s; next: %s\n", event.Item, event.ParkClass, event.Detail, event.Next)
		case "question":
			fmt.Fprintf(out, "Event: %s question: %s; next: %s\n", event.Item, event.Detail, event.Next)
		default:
			fmt.Fprintf(out, "Event: %s %s %s; next: %s\n", event.Item, event.Kind, event.Detail, event.Next)
		}
	}
	fmt.Fprintf(out, "Queue: %s", report.Queue)
	if report.Queue == "owner-gone" {
		fmt.Fprint(out, "; next: roundfix deliver resume")
	}
	fmt.Fprintln(out)
	for _, item := range report.Items {
		fmt.Fprintf(out, "Item: %s %s", item.Item, item.Stage)
		if item.Blocker != "" {
			fmt.Fprintf(out, " %s", item.Blocker)
		}
		fmt.Fprintln(out)
	}
}
