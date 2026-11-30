
package downloader

import (
	"context"
	"strings"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestRateLimitedReaderBurst(t *testing.T) {
	reader := newRateLimitedReader(
		context.Background(),
		strings.NewReader("abcdef"),
		rate.NewLimiter(rate.Inf, 3),
	)

	buffer := make([]byte, 6)

	n, err := reader.Read(buffer)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if n != 3 {
		t.Errorf("expected 3 bytes, got %d", n)
	}

	if string(buffer[:n]) != "abc" {
		t.Errorf("expected abc, got %q", buffer[:n])
	}
}

func TestRateLimitedReaderCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	reader := newRateLimitedReader(
		ctx,
		strings.NewReader("hello"),
		rate.NewLimiter(rate.Limit(1), 1),
	)

	_, err := reader.Read(make([]byte, 5))

	if err == nil {
		t.Fatal("expected context cancellation error")
	}

	if err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestSetMaxDownloadSpeed(t *testing.T) {
	d := &Downloader{
		speedLimiter: rate.NewLimiter(rate.Inf, 10),
	}

	tests := []struct {
		name  string
		speed int64
		want  rate.Limit
	}{
		{"set speed", 1024, rate.Limit(1024)},
		{"disable with zero", 0, rate.Inf},
		{"disable with negative", -1, rate.Inf},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			d.SetMaxDownloadSpeed(test.speed)

			if got := d.speedLimiter.Limit(); got != test.want {
				t.Errorf("expected limit %v, got %v", test.want, got)
			}
		})
	}
}

func TestRateLimitedReaderWaitsForTokens(t *testing.T) {
	limiter := rate.NewLimiter(rate.Limit(100), 1)

	reader := newRateLimitedReader(
		context.Background(),
		strings.NewReader("ab"),
		limiter,
	)

	buffer := make([]byte, 1)

	if _, err := reader.Read(buffer); err != nil {
		t.Fatalf("first Read failed: %v", err)
	}

	start := time.Now()

	if _, err := reader.Read(buffer); err != nil {
		t.Fatalf("second Read failed: %v", err)
	}

	if elapsed := time.Since(start); elapsed < 5*time.Millisecond {
		t.Errorf("expected reader to wait for tokens, returned after %v", elapsed)
	}
}
