
package downloader

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want Kind
	}{
		{"canceled", context.Canceled, KindCanceled},
		{"deadline exceeded", context.DeadlineExceeded, KindOffline},
		{"bad range", ErrBadRange, KindFallback},
		{"short body", ErrShortBody, KindFallback},
		{"range ignored", ErrRangeIgnored, KindFallback},
		{"stalled", ErrStalled, KindOffline},
		{"unexpected EOF", io.ErrUnexpectedEOF, KindOffline},
		{"EOF", io.EOF, KindOffline},
		{"request timeout", &StatusError{Code: http.StatusRequestTimeout}, KindTransient},
		{"too many requests", &StatusError{Code: http.StatusTooManyRequests}, KindTransient},
		{"server error", &StatusError{Code: http.StatusInternalServerError}, KindTransient},
		{"not found", &StatusError{Code: http.StatusNotFound}, KindPermanent},
		{"body read error", errBodyRead, KindTransient},
		{"unknown error", errors.New("unknown"), KindPermanent},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := classify(test.err); got != test.want {
				t.Errorf("expected %v, got %v", test.want, got)
			}
		})
	}
}

func TestClassifyNetworkError(t *testing.T) {
	err := &net.OpError{
		Op:  "dial",
		Net: "tcp",
		Err: errors.New("connection refused"),
	}

	if got := classify(err); got != KindOffline {
		t.Errorf("expected KindOffline, got %v", got)
	}
}

func TestBodyReader(t *testing.T) {
	originalErr := errors.New("connection reset")

	reader := bodyReader{
		reader: errorReader{err: originalErr},
	}

	_, err := reader.Read(make([]byte, 10))

	if !errors.Is(err, errBodyRead) {
		t.Error("expected error to wrap errBodyRead")
	}

	if !errors.Is(err, originalErr) {
		t.Error("expected original error to be preserved")
	}
}

func TestBodyReaderEOF(t *testing.T) {
	reader := bodyReader{reader: emptyReader{}}

	_, err := reader.Read(make([]byte, 10))

	if err != io.EOF {
		t.Errorf("expected io.EOF, got %v", err)
	}
}

type errorReader struct {
	err error
}

func (r errorReader) Read([]byte) (int, error) {
	return 0, r.err
}

type emptyReader struct{}

func (emptyReader) Read([]byte) (int, error) {
	return 0, io.EOF
}
