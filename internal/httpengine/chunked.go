package httpengine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/omarSemgey/The-Loader/internal/database"
	"github.com/omarSemgey/The-Loader/internal/monitor"
)

func (d *Engine) startChunkDownload(ctx context.Context, download database.Download, newDownload bool, info RequestInfo, file *os.File) error {
	var wg sync.WaitGroup

	partCount := int64(d.config.MaxConnections)
	partSize := download.FileSize / int64(partCount)

	if newDownload {
		parts := make([]database.DownloadPart, 0, partCount)

		for i := int64(0); i < partCount; i++ {
			startOffset := partSize * i
			endOffset := partSize * (i + 1)

			if i == partCount-1 {
				endOffset = download.FileSize
			}

			parts = append(parts, database.DownloadPart{StartOffset: startOffset, EndOffset: endOffset, CurrentOffset: startOffset})
		}

		err := d.db.CreateDownloadParts(download.ID, parts)
		if err != nil {
			return err
		}
	}

	parts, err := d.db.GetDownloadParts(download.ID)
	if err != nil {
		return err
	}

	chunkCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errs := make([]error, len(parts))

	for i, part := range parts {
		i, part := i, part

		wg.Go(func() {
			defer recoverIntoError(&errs[i])

			err := d.downloadPart(chunkCtx, download, part, info, file)
			errs[i] = err

			if errors.Is(err, ErrFallbackToSequential) {
				cancel()
			}
		})
	}

	wg.Wait()

	return errors.Join(errs...)
}

func (d *Engine) validateContentRange(resp *http.Response, expectedStart int64, expectedEnd int64, expectedTotal int64) error {
	contentRange := resp.Header.Get("Content-Range")

	var start, end, total int64

	n, err := fmt.Sscanf(contentRange, "bytes %d-%d/%d", &start, &end, &total)

	if err != nil || n != 3 {
		return fmt.Errorf("%w: %q", ErrBadRange, contentRange)
	}

	if start != expectedStart {
		return fmt.Errorf("%w: start expected %d, got %d", ErrBadRange, expectedStart, start)
	}

	if end != expectedEnd {
		return fmt.Errorf("%w: end expected %d, got %d", ErrBadRange, expectedEnd, end)
	}

	if total != expectedTotal {
		return fmt.Errorf("%w: total expected %d, got %d", ErrBadRange, expectedTotal, total)
	}

	return nil
}

func (d *Engine) downloadPart(ctx context.Context, download database.Download, part database.DownloadPart, info RequestInfo, file *os.File) error {
	if download.ChunkSize <= 0 {
		return fmt.Errorf("invalid chunk size: %d", download.ChunkSize)
	}

	position := part.CurrentOffset

	for position < part.EndOffset {
		end := min(position+download.ChunkSize, part.EndOffset) - 1

		err := d.retry(ctx, d.config.ChunkRetry, fmt.Sprintf("downloading part %d of download %d", part.ID, download.ID), download.ID, func() error {
			attemptStart := position
			nextPosition, bytesRead, err := d.fetchRange(ctx, download, part.ID, file, position, end, info)

			position = max(position, nextPosition)

			if err != nil {
				committedBytes := max(int64(0), nextPosition-attemptStart)
				discardedBytes := max(int64(0), bytesRead-committedBytes)

				d.monitor.SubtractDownloadBytes(download.ID, discardedBytes)

				return fmt.Errorf("downloading range: %w", err)
			}

			return nil
		})

		if err != nil {
			return fmt.Errorf("part %d at offset %d: %w", part.ID, position, err)
		}
	}

	return nil
}

func (d *Engine) fetchRange(ctx context.Context, download database.Download, partID int64, file *os.File, start, end int64, info RequestInfo) (int64, int64, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, info.URL, nil)

	if err != nil {
		return start, 0, err
	}

	info.applyHeaders(request)

	request.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))

	if download.ETag != "" && !strings.HasPrefix(download.ETag, "W/") {
		request.Header.Set("If-Range", download.ETag)
	} else if download.LastModified != "" {
		request.Header.Set("If-Range", download.LastModified)
	}

	response, err := d.client.Do(request)

	if err != nil {
		return start, 0, err
	}

	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusPartialContent:
	case http.StatusOK:
		return start, 0, ErrRangeIgnored
	default:
		return start, 0, &StatusError{Code: response.StatusCode}
	}

	err = d.validateContentRange(response, start, end, download.FileSize)

	if err != nil {
		return start, 0, err
	}

	writer := &checkpointWriter{
		destination:    io.NewOffsetWriter(file, start),
		file:           file,
		db:             d.db,
		partID:         partID,
		offset:         start,
		lastCheckpoint: start,
		checkpointSize: d.config.ProgressCheckpointSize,
	}

	limiterReader := d.speedLimiter.Reader(ctx, response.Body)
	errorReader := bodyReader{limiterReader}
	monitorReader := monitor.NewReader(errorReader, d.monitor, download.ID)

	countReader := &countingReader{
		reader: monitorReader,
	}

	expected := end - start + 1

	_, copyErr := io.CopyN(writer, countReader, expected)

	position, saveErr := writer.checkpoint()

	return position, countReader.bytesRead, errors.Join(copyErr, saveErr)
}

func (d *Engine) calculateChunkSize(partSize int64, initialResponseTime time.Duration) int64 {
	initialSize := d.config.InitialChunkSize
	minSize := d.config.MinChunkSize
	maxSize := d.config.MaxChunkSize

	if initialResponseTime > d.config.HighLatencyThreshold {
		initialSize *= 2
	}

	if initialResponseTime < d.config.LowLatencyThreshold {
		initialSize /= 2
	}

	if initialSize < minSize {
		initialSize = minSize
	}

	if initialSize > maxSize {
		initialSize = maxSize
	}

	if initialSize > partSize {
		initialSize = partSize
	}

	return initialSize
}
