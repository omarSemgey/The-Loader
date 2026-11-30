
package downloader

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRetrySuccess(t *testing.T) {
	calls := 0

	err := retry(context.Background(), RetryPolicy{}, "test", func() error {
		calls++
		return nil
	})

	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	if calls != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

func TestRetryPermanentError(t *testing.T) {
	calls := 0
	expectedErr := errors.New("permanent error")

	err := retry(context.Background(), RetryPolicy{}, "test", func() error {
		calls++
		return expectedErr
	})

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected original error, got %v", err)
	}

	if calls != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

func TestRetryTransientError(t *testing.T) {
	calls := 0
	policy := RetryPolicy{
		MaxAttempts: 3,
		BaseDelay:   time.Millisecond,
		MaxDelay:    time.Millisecond,
	}

	err := retry(context.Background(), policy, "test", func() error {
		calls++
		return &StatusError{Code: 500}
	})

	if err == nil {
		t.Fatal("expected retry to give up")
	}

	if !strings.Contains(err.Error(), "giving up after 3 attempts") {
		t.Errorf("unexpected error: %v", err)
	}

	if calls != 3 {
		t.Errorf("expected 3 calls, got %d", calls)
	}
}

func TestRetryTransientThenSuccess(t *testing.T) {
	calls := 0
	policy := RetryPolicy{
		MaxAttempts: 3,
		BaseDelay:   time.Millisecond,
		MaxDelay:    time.Millisecond,
	}

	err := retry(context.Background(), policy, "test", func() error {
		calls++

		if calls < 3 {
			return &StatusError{Code: 503}
		}

		return nil
	})

	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	if calls != 3 {
		t.Errorf("expected 3 calls, got %d", calls)
	}
}

func TestRetryOfflineUntilCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	calls := 0
	policy := RetryPolicy{
		BaseDelay: 2 * time.Millisecond,
		MaxDelay:  2 * time.Millisecond,
	}

	err := retry(ctx, policy, "test", func() error {
		calls++

		if calls == 3 {
			cancel()
		}

		return context.DeadlineExceeded
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if calls != 3 {
		t.Errorf("expected 3 calls, got %d", calls)
	}
}

func TestRetryCanceledBeforeFirstAttempt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	calls := 0

	err := retry(ctx, RetryPolicy{}, "test", func() error {
		calls++
		return context.DeadlineExceeded
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if calls != 0 {
		t.Errorf("expected 0 call, got %d", calls)
	}
}