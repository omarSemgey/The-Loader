package limiter

import (
	"context"
	"io"

	"golang.org/x/time/rate"
)

type Limiter struct {
	rate *rate.Limiter
}

type reader struct {
	ctx     context.Context
	reader  io.Reader
	limiter *rate.Limiter
}

func New(burst int) *Limiter {
	return &Limiter{rate: rate.NewLimiter(rate.Inf, burst)}
}

func (l *Limiter) SetSpeed(bytesPerSecond int64) {
	if bytesPerSecond <= 0 {
		l.rate.SetLimit(rate.Inf)
		return
	}
	l.rate.SetLimit(rate.Limit(bytesPerSecond))
}

func (l *Limiter) Rate() *rate.Limiter {
	return l.rate
}

func (l *Limiter) Reader(ctx context.Context, r io.Reader) io.Reader {
	return &reader{ctx: ctx, reader: r, limiter: l.rate}
}

func (r *reader) Read(p []byte) (int, error) {
	if len(p) > r.limiter.Burst() {
		p = p[:r.limiter.Burst()]
	}
	n, err := r.reader.Read(p)
	if n > 0 {
		if waitErr := r.limiter.WaitN(r.ctx, n); waitErr != nil {
			return n, waitErr
		}
	}
	return n, err
}
