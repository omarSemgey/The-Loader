package httpengine

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/omarSemgey/The-Loader/internal/monitor"
)

func (d *Engine) startSequentialDownload(ctx context.Context, downloadID int64, info RequestInfo, file *os.File) error {
	return d.retry(ctx, d.config.ChunkRetry, fmt.Sprintf("downloading %d", downloadID), downloadID, func() error {
		err := rewind(file)

		if err != nil {
			return fmt.Errorf("rewind download file: %w", err)
		}

		d.monitor.ResetDownload(downloadID)

		err = d.sequentialDownload(info, downloadID, file, ctx)

		if err != nil {
			return fmt.Errorf("downloading: %w", err)
		}

		return nil
	})
}

func (d *Engine) sequentialDownload(info RequestInfo, downloadID int64, file *os.File, ctx context.Context) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, info.URL, nil)

	if err != nil {
		return err
	}

	info.applyHeaders(request)

	response, err := d.client.Do(request)

	if err != nil {
		return err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return &StatusError{Code: response.StatusCode}
	}

	limiterReader := d.speedLimiter.Reader(ctx, response.Body)
	errorReader := bodyReader{limiterReader}
	monitorReader := monitor.NewReader(errorReader, d.monitor, downloadID)

	_, err = io.Copy(file, monitorReader)

	if err != nil {
		return err
	}
	err = file.Sync()

	if err != nil {
		return fmt.Errorf("failed to sync download file: %w", err)
	}

	return nil
}

func rewind(file *os.File) error {
	err := file.Truncate(0)
	if err != nil {
		return err
	}

	_, err = file.Seek(0, io.SeekStart)
	return err
}
