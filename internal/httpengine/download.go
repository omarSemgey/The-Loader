package httpengine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/omarSemgey/The-Loader/internal/database"
)

type countingReader struct {
	reader    io.Reader
	bytesRead int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.bytesRead += int64(n)
	return n, err
}

func (d *Engine) StartDownload(info RequestInfo) (int64, error) {
	info.separateSensitiveHeaders()
	metadataCtx, metadataCancel := context.WithCancel(context.Background())

	defer metadataCancel()

	downloadMetadata, err := d.getDownloadMetadata(metadataCtx, info)

	if err != nil {
		return 0, err
	}

	chunkSize := int64(0)

	if downloadMetadata.rangeSupported && downloadMetadata.size > 0 {
		partCount := d.config.MaxConnections
		partSize := downloadMetadata.size / int64(partCount)
		chunkSize = d.calculateChunkSize(partSize, downloadMetadata.initialResponseTime)
	}

	err = os.MkdirAll(d.config.DownloadDirectory, 0755)

	if err != nil {
		return 0, fmt.Errorf("create download directory: %w", err)
	}

	name := safeFileName(downloadMetadata.name)
	filePath := filepath.Join(d.config.DownloadDirectory, name)

	exists, err := fileExists(filePath)

	if err != nil {
		return 0, err
	}

	if exists {
		if d.onFileConflict == nil {
			return 0, fmt.Errorf("file already exists and no conflict handler is configured: %s", filePath)
		}

		switch d.onFileConflict(filePath) {
		case FileConflictOverwrite:
		case FileConflictKeepBoth:
			ext := filepath.Ext(name)
			base := strings.TrimSuffix(name, ext)

			for i := 1; ; i++ {
				name = fmt.Sprintf("%s (%d)%s", base, i, ext)
				filePath = filepath.Join(d.config.DownloadDirectory, name)

				exists, err = fileExists(filePath)
				if err != nil {
					return 0, err
				}

				if !exists {
					break
				}
			}

		case FileConflictCancel:
			return 0, ErrCancelledByUser
		}
	}

	downloadData := database.Download{
		URL:                 info.URL,
		FilePath:            filePath,
		FileSize:            downloadMetadata.size,
		RangeSupported:      downloadMetadata.rangeSupported,
		ChunkSize:           chunkSize,
		ETag:                downloadMetadata.etag,
		LastModified:        downloadMetadata.lastModified,
		Checksum:            downloadMetadata.checksum,
		RequiresCredentials: info.Cookie != "" || info.Authorization != "",
		Referrer:            info.Referrer,
		UserAgent:           info.UserAgent,
		Headers:             info.Headers,
	}

	downloadID, err := d.db.CreateDownload(downloadData)

	if err != nil {
		return 0, err
	}

	err = d.Credentials.save(downloadID, downloadCredentials{
		Cookie:        info.Cookie,
		Authorization: info.Authorization,
	})

	if err != nil {
		deleteDownloadErr := d.db.DeleteDownload(downloadID)
		return 0, errors.Join(err, deleteDownloadErr)
	}

	d.monitor.RegisterDownload(downloadID, 0, downloadData.FileSize)

	d.scheduleDownload(downloadID, true)

	return downloadID, nil
}

func (d *Engine) runDownload(ctx context.Context, downloadID int64, newDownload bool) error {
	err := d.executeDownload(ctx, downloadID, newDownload)

	if ctx.Err() != nil {
		return nil
	}

	if err != nil {
		stateErr := d.db.SetDownloadFailed(downloadID)

		if stateErr == nil {
			d.notifyDownloadFinished(downloadID, false)
		}

		return errors.Join(err, stateErr)
	}

	err = d.db.SetDownloadCompleted(downloadID)

	if err != nil {
		return err
	}

	d.notifyDownloadFinished(downloadID, true)

	return err
}

func (d *Engine) executeDownload(ctx context.Context, downloadID int64, newDownload bool) error {
	download, err := d.db.GetDownload(downloadID)
	if err != nil {
		return err
	}

	flags := os.O_WRONLY | os.O_CREATE

	if newDownload {
		flags |= os.O_TRUNC
	}

	file, err := os.OpenFile(download.FilePath, flags, 0644)

	if err != nil {
		return err
	}

	defer file.Close()

	info := RequestInfo{
		URL:       download.URL,
		Referrer:  download.Referrer,
		UserAgent: download.UserAgent,
		Headers:   download.Headers,
	}

	credentials, err := d.Credentials.Get(downloadID)

	if err != nil {
		return err
	}

	info.Cookie = credentials.Cookie
	info.Authorization = credentials.Authorization

	sequential := !download.RangeSupported || download.FileSize < 0

	if sequential {
		err = d.startSequentialDownload(ctx, downloadID, info, file)
	} else {
		err = d.startChunkDownload(ctx, download, newDownload, info, file)

		if errors.Is(err, ErrFallbackToSequential) {
			slog.Info("Restarting download sequentially", "download_id", downloadID)

			d.monitor.ResetDownload(downloadID)

			err = d.db.SetDownloadRangeUnsupported(downloadID)

			if err != nil {
				return fmt.Errorf("mark download as range unsupported: %w", err)
			}

			sequential = true
			err = d.startSequentialDownload(ctx, downloadID, info, file)
		}
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	if err != nil {
		return err
	}

	if sequential {
		err = d.verifySequentialDownloadFinishedSuccessfully(downloadID)
	} else {
		err = d.verifyChunkDownloadFinishedSuccessfully(downloadID)
	}

	if err != nil {
		return err
	}

	return d.verifyDownloadChecksum(download)
}
