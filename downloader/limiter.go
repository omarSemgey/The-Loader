package downloader

import (
	"context"
	"io"

	"golang.org/x/time/rate"
)

type rateLimitedReader struct {
	reader  io.Reader
	limiter *rate.Limiter
	ctx     context.Context
}

func newRateLimitedReader(ctx context.Context, reader io.Reader, limiter *rate.Limiter) *rateLimitedReader {
	return &rateLimitedReader{
		reader:  reader,
		limiter: limiter,
		ctx:     ctx,
	}
}

func (r *rateLimitedReader) Read(p []byte) (int, error) {
	if len(p) > r.limiter.Burst() {
		p = p[:r.limiter.Burst()]
	}

	n, err := r.reader.Read(p)

	if n > 0 {
		waitErr := r.limiter.WaitN(r.ctx, n)
		if waitErr != nil {
			return n, waitErr
		}
	}

	return n, err
}

func (d *Downloader) SetMaxDownloadSpeed(bytesPerSecond int64) {
	if bytesPerSecond <= 0 {
		d.speedLimiter.SetLimit(rate.Inf)
		return
	}

	d.speedLimiter.SetLimit(rate.Limit(bytesPerSecond))
}
