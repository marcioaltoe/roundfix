//go:build !windows

package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// queueWaitLockPollInterval keeps lock contention responsive to cancellation.
const queueWaitLockPollInterval = 10 * time.Millisecond

// acquireQueueWaitLock serializes comparison, output and state replacement.
// The OS releases the advisory lock if a waiting process dies.
func acquireQueueWaitLock(ctx context.Context, file *os.File) error {
	timer := time.NewTimer(queueWaitLockPollInterval)
	defer timer.Stop()
	for {
		err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return nil
		}
		if !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EAGAIN) {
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
	return unix.Flock(int(file.Fd()), unix.LOCK_UN)
}
