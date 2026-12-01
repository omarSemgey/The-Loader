package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/monitor"
)

type checkpointWriter struct {
    destination    io.Writer
    file           *os.File
    db             *database.Store
    partID         int64
    offset         int64
    lastCheckpoint int64
	checkpointSize int64
}

func (d *Downloader) StartDownload(info RequestInfo) (int64, error) {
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

	name := downloadMetadata.name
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
		Headers: info.Headers,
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

func (d *Downloader) runDownload(ctx context.Context, downloadID int64, newDownload bool) error {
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

	err = d.db.SetDownloadCompleted(downloadID); 

	if  err != nil {
		return err
	}

	d.notifyDownloadFinished(downloadID, true)

	return err
}

func (d *Downloader) startSequentialDownload(ctx context.Context, downloadID int64, info RequestInfo, file *os.File) error {
	return d.retry(ctx, d.config.ChunkRetry, fmt.Sprintf("downloading %d", downloadID), downloadID, func() error {
			err := rewind(file)

			if err != nil{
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

func (d *Downloader) startChunkDownload(ctx context.Context, download database.Download, newDownload bool, info RequestInfo, file *os.File) error {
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

func (d *Downloader) sequentialDownload(info RequestInfo, downloadID int64, file *os.File, ctx context.Context) error {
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

	limiterReader := newRateLimitedReader(ctx, response.Body, d.speedLimiter)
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

func (d *Downloader) verifyChunkDownloadFinishedSuccessfully(downloadID int64) error {
	download, err := d.db.GetDownload(downloadID)

	if err != nil {
		return err
	}

	downloadParts, err := d.db.GetDownloadParts(downloadID)

	if err != nil {
		return err
	}

	for _, part := range downloadParts {
		if part.CurrentOffset != part.EndOffset {
			return fmt.Errorf("part current offset doesn't match end offset: currentOffset %d bytes, EndOffset %d", part.CurrentOffset, part.EndOffset)
		}
	}

	fileInfo, err := os.Stat(download.FilePath)

	if err != nil {
		return err
	}

	if fileInfo.Size() != download.FileSize {
		return fmt.Errorf("download file is not the expected size: got %d bytes, expected %d", fileInfo.Size(), download.FileSize)
	}

	return nil
}

func (d *Downloader) verifySequentialDownloadFinishedSuccessfully(downloadID int64) error {
	download, err := d.db.GetDownload(downloadID)

	if err != nil {
		return err
	}

	fileInfo, err := os.Stat(download.FilePath)

	if err != nil {
		return err
	}

	if fileInfo.Size() != download.FileSize && download.FileSize > 0 {
		return fmt.Errorf("download file is not the expected size: got %d bytes, expected %d", fileInfo.Size(), download.FileSize)
	}

	return nil
}

func (d *Downloader) validateContentRange(resp *http.Response, expectedStart int64, expectedEnd int64, expectedTotal int64) error {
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

func (d *Downloader) downloadPart(ctx context.Context, download database.Download, part database.DownloadPart, info RequestInfo, file *os.File) error {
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
				committedBytes := max(int64(0), nextPosition - attemptStart)
				discardedBytes := max(int64(0), bytesRead - committedBytes)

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

func (d *Downloader) fetchRange(ctx context.Context, download database.Download, partID int64, file *os.File, start, end int64, info RequestInfo) (int64, int64, error) {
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

	err = d.validateContentRange(response, start, end, download.FileSize);
	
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

	limiterReader := newRateLimitedReader(ctx, response.Body, d.speedLimiter)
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

func (d *Downloader) executeDownload(ctx context.Context, downloadID int64, newDownload bool) error {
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

			err = d.db.SetDownloadRangeUnsupported(downloadID); 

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

func (d *Downloader) calculateChunkSize(partSize int64, initialResponseTime time.Duration) int64 {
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

func (w *checkpointWriter) Write(p []byte) (int, error) {
	n, err := w.destination.Write(p)
	w.offset += int64(n)
 
	if err != nil {
		return n, err
	}
 
	if w.offset - w.lastCheckpoint >= w.checkpointSize {
		_, err = w.checkpoint()
	}
 
	return n, err
}
 
func (w *checkpointWriter) checkpoint() (int64, error) {
	if w.offset == w.lastCheckpoint {
		return w.lastCheckpoint, nil
	}
 
	err := w.file.Sync()

	if err != nil {
		return w.lastCheckpoint, fmt.Errorf("sync download file: %w", err)
	}
 
	err = w.db.UpdateDownloadPart(w.partID, w.offset)

	if err != nil {
		return w.lastCheckpoint, fmt.Errorf("save download progress: %w", err)
	}
 
	w.lastCheckpoint = w.offset
 
	return w.lastCheckpoint, nil
}

type countingReader struct {
    reader    io.Reader
    bytesRead int64
}

func (r *countingReader) Read(p []byte) (int, error) {
    n, err := r.reader.Read(p)
    r.bytesRead += int64(n)
    return n, err
}

func rewind(file *os.File) error {
	err := file.Truncate(0)
	if err != nil {
		return err
	}

	_, err = file.Seek(0, io.SeekStart)
	return err
}