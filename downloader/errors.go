package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
)

type Kind int

const (
	KindPermanent Kind = iota // retrying won't help (zero value, so unknown errors fail loudly)
	KindTransient             // worth retrying with backoff
	KindOffline
	KindCanceled // paused/cancelled by the user, not a failure
	KindFallback // ranged downloading can't be trusted on this server: redo it as one sequential download
)

var (
	ErrBadRange             = errors.New("invalid Content-Range")
	ErrShortBody            = errors.New("incomplete chunk")
	ErrRangeIgnored         = errors.New("server ignored Range request")
	ErrStalled              = errors.New("download stalled: no data received")
	ErrFallbackToSequential = errors.New("falling back to sequential download")
	errBodyRead             = errors.New("reading response body")
)

type StatusError struct{ Code int }

func (e *StatusError) Error() string {
	return fmt.Sprintf("unexpected status %d", e.Code)
}

func classify(err error) Kind {
	var statusErr *StatusError
	var opErr *net.OpError
	var netErr net.Error

	switch {
	case errors.Is(err, context.Canceled):
		return KindCanceled

	case errors.Is(err, ErrBadRange), errors.Is(err, ErrShortBody), errors.Is(err, ErrRangeIgnored):
		return KindFallback

	case errors.Is(err, ErrStalled), errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, io.EOF), errors.Is(err, context.DeadlineExceeded):
		return KindOffline

	case errors.As(err, &opErr):
		return KindOffline

	case errors.As(err, &netErr) && netErr.Timeout():
		return KindOffline

	case errors.As(err, &statusErr):
		if statusErr.Code == http.StatusRequestTimeout || statusErr.Code == http.StatusTooManyRequests || statusErr.Code >= 500 {
			return KindTransient
		}
		return KindPermanent

	case errors.Is(err, errBodyRead):
		return KindTransient
	}

	return KindPermanent
}

type bodyReader struct{ reader io.Reader }

func (r bodyReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if err != nil && err != io.EOF {
		err = fmt.Errorf("%w: %w", errBodyRead, err)
	}
	return n, err
}
