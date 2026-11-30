package downloader

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"
)

type RetryPolicy struct {
	MaxAttempts    int
	BaseDelay      time.Duration
	MaxDelay       time.Duration
	WaitForNetwork bool
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (p RetryPolicy) delay(attempt int) time.Duration {
	delay := min(p.BaseDelay<<min(attempt, 20), p.MaxDelay)
	if delay <= 0 {
		return 0
	}
	return delay/2 + rand.N(delay/2)
}

func (d *Downloader) retry(ctx context.Context, policy RetryPolicy, task string,downloadID int64,  op func() error) error {
	var transientFailures, offlineFailures int

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := op()

		if err == nil {
			if transientFailures+offlineFailures > 0 {
				slog.Info("The problem went away and the task succeeded after retrying.", "task", task, "temporary errors", transientFailures, "network errors", offlineFailures)
			}

			return nil
		}

		kind := classify(err)
		var wait time.Duration

		switch kind {
		case KindOffline:
			wait = policy.delay(offlineFailures)

			if offlineFailures == 0 {
				slog.Warn("The network is unreachable. Will keep retrying until it comes back.", "task", task, "next attempt in", wait, "error", err)
			} else {
				slog.Debug("The network is still unreachable.", "task", task, "failed attempts so far", offlineFailures+1, "next attempt in", wait, "error", err)
			}

			offlineFailures++

		case KindTransient:
			transientFailures++

			if transientFailures >= policy.MaxAttempts {
				return fmt.Errorf("giving up after %d attempts: %w", policy.MaxAttempts, err)
			}

			wait = policy.delay(transientFailures - 1)

			slog.Warn("A temporary error happened. Retrying.", "task", task, "attempt", fmt.Sprintf("%d of %d", transientFailures, policy.MaxAttempts), "next attempt in", wait, "error", err)

		case KindFallback:
			slog.Warn("The server cannot reliably handle range requests. Falling back to sequential downloading.", "task", task, "download_id", downloadID, "error", err, )

			return fmt.Errorf("%w: %v", ErrFallbackToSequential, err)

		default:
			return err
		}

		if sleepErr := sleep(ctx, wait); sleepErr != nil {
			return sleepErr
		}
	}
}
