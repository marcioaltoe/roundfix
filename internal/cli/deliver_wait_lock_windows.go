//go:build windows

package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

// queueWaitLockPollInterval keeps lock contention responsive to cancellation.
const queueWaitLockPollInterval = 10 * time.Millisecond

// acquireQueueWaitLock serializes comparison, output and state replacement.
// The OS releases the advisory lock if a waiting process dies.
func acquireQueueWaitLock(ctx context.Context, file *os.File) error {
	timer := time.NewTimer(queueWaitLockPollInterval)
	defer timer.Stop()
	for {
		overlapped := &windows.Overlapped{}
		err := windows.LockFileEx(
			windows.Handle(file.Fd()),
			windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
			0,
			1,
			0,
			overlapped,
		)
		if err == nil {
			return nil
		}
		if !errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			return fmt.Errorf("acquire Queue Wait lock: %w", err)
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(queueWaitLockPollInterval)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// releaseQueueWaitLock ends one comparison and report transaction.
func releaseQueueWaitLock(file *os.File) error {
	return windows.UnlockFileEx(windows.Handle(file.Fd()), 0, 1, 0, &windows.Overlapped{})
}
