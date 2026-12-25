
package limiter

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"golang.org/x/time/rate"
)

func TestNew(t *testing.T) {
	const burst = 512

	l := New(burst)

	if l == nil {
		t.Fatal("New returned nil")
	}

	if got := l.Rate().Burst(); got != burst {
		t.Errorf("expected burst %d, got %d", burst, got)
	}

	if got := l.Rate().Limit(); got != rate.Inf {
		t.Errorf("expected unlimited rate, got %v", got)
	}
}

func TestSetSpeed(t *testing.T) {
	tests := []struct {
		name  string
		speed int64
		want  rate.Limit
	}{
		{name: "positive speed", speed: 1024, want: 1024},
		{name: "zero speed", speed: 0, want: rate.Inf},
		{name: "negative speed", speed: -1, want: rate.Inf},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(512)
			l.SetSpeed(tt.speed)

			if got := l.Rate().Limit(); got != tt.want {
				t.Errorf("expected rate %v, got %v", tt.want, got)
			}
		})
	}
}

func TestSetSpeedPreservesBurst(t *testing.T) {
	const burst = 256

	l := New(burst)
	l.SetSpeed(1024)
	l.SetSpeed(2048)

	if got := l.Rate().Burst(); got != burst {
		t.Errorf("expected burst %d, got %d", burst, got)
	}
}

type trackingReader struct {
	io.Reader
	maxRead int
	calls   int
}

func (r *trackingReader) Read(p []byte) (int, error) {
	r.calls++

	if len(p) > r.maxRead {
		r.maxRead = len(p)
	}

	return r.Reader.Read(p)
}

func TestReaderRespectsBurst(t *testing.T) {
	const burst = 4

	source := &trackingReader{
		Reader: strings.NewReader("abcdefghij"),
	}

	l := New(burst)
	r := l.Reader(context.Background(), source)

	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}

	if string(got) != "abcdefghij" {
		t.Errorf("unexpected data: %q", got)
	}

	if source.maxRead > burst {
		t.Errorf("reader exceeded burst: max read %d, burst %d", source.maxRead, burst)
	}

	if source.maxRead != burst {
		t.Errorf("expected maximum read size %d, got %d", burst, source.maxRead)
	}

	if source.calls < 3 {
		t.Errorf("expected multiple underlying reads, got %d", source.calls)
	}
}

func TestReaderPropagatesUnderlyingError(t *testing.T) {
	expectedErr := errors.New("underlying read failed")

	source := errorReader{err: expectedErr}
	r := New(512).Reader(context.Background(), source)

	buf := make([]byte, 16)
	n, err := r.Read(buf)

	if n != 3 {
		t.Errorf("expected 3 bytes, got %d", n)
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if string(buf[:n]) != "abc" {
		t.Errorf("unexpected data: %q", buf[:n])
	}
}

type errorReader struct {
	err error
}

func (r errorReader) Read(p []byte) (int, error) {
	return copy(p, "abc"), r.err
}

func TestReaderReturnsContextError(t *testing.T) {
	l := New(8)
	l.SetSpeed(1)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	r := l.Reader(ctx, strings.NewReader("abc"))

	buf := make([]byte, 3)
	n, err := r.Read(buf)

	if n != 3 {
		t.Errorf("expected 3 bytes, got %d", n)
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}

	if string(buf[:n]) != "abc" {
		t.Errorf("unexpected data: %q", buf[:n])
	}
}
