package downloader

import (
	"context"
	"errors"
	"fmt"
	"os"
)

type activeDownload struct {
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
}

func (d *Downloader) ToggleDownload(downloadID int64) error {
	d.activeDownloadsMu.Lock()
	_, exists := d.activeDownloads[downloadID]
	d.activeDownloadsMu.Unlock()

	if exists {
		return d.PauseDownload(downloadID)
	}

	return d.ResumeDownload(downloadID, true)
}

func (d *Downloader) PauseDownload(downloadID int64) error {
	err := d.db.SetDownloadPaused(downloadID)
	if err != nil {
		return err
	}

	d.StopDownload(downloadID)

	return nil
}

func (d *Downloader) ResumeDownload(downloadID int64, resume bool) error {
	fresh, err := d.neverStarted(downloadID)
	if err != nil {
		return err
	}

	if fresh {
		d.scheduleDownload(downloadID, true)
		return nil
	}

	err = d.prepareDownload(downloadID, resume)

	if err != nil {
		return err
	}
	
	d.scheduleDownload(downloadID, false)

	return nil
}

func (d *Downloader) validateDownload(downloadID int64, resume bool) error {
	download, err := d.db.GetDownload(downloadID)

	if err != nil {
		return err
	}

	if resume && (download.FileSize < 0 || !download.RangeSupported) {
		return fmt.Errorf("download %d is sequential", downloadID)
	}

	if download.FilePath == "" {
		return fmt.Errorf("download %d has an empty file path", downloadID)
	}

	exists, err := fileExists(download.FilePath)

	if err != nil {
		return err
	}

	if !exists {
		return fmt.Errorf("download %d doesn't have a file on disk", downloadID)
	}

	return nil
}

func (d *Downloader) validateRemoteFile(downloadID int64) error {
	download, err := d.db.GetDownload(downloadID)

	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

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

	metadata, err := d.getDownloadMetadata(ctx, info)

	if err != nil {
		return err
	}

	if download.ETag != "" {
		if metadata.etag == "" || metadata.etag != download.ETag {
			return fmt.Errorf("remote file ETag has changed")
		}

		return nil
	}

	if download.LastModified != "" {
		if metadata.lastModified == "" || metadata.lastModified != download.LastModified {
			return fmt.Errorf("remote file Last-Modified has changed")
		}

		return nil
	}

	return fmt.Errorf("cannot verify remote file identity: no saved ETag or Last-Modified")
}

func (d *Downloader) prepareDownload(downloadID int64, resume bool) error {
	err := d.validateDownload(downloadID, resume)

	if err == nil {
		err = d.validateRemoteFile(downloadID)
	}

	if err == nil {
		return err
	}

	if classify(err) == KindPermanent {
		return errors.Join(err, d.db.SetDownloadFailed(downloadID))
	}

	return err
}

func fileExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (d *Downloader) StopDownload(downloadID int64) {
	d.activeDownloadsMu.Lock()
	download, exists := d.activeDownloads[downloadID]
	d.activeDownloadsMu.Unlock()

	if !exists {
		return
	}

	download.cancel()
	<-download.done
}

func (d *Downloader) neverStarted(downloadID int64) (bool, error) {
	download, err := d.db.GetDownload(downloadID)
	if err != nil {
		return false, err
	}

	exists, err := fileExists(download.FilePath)
	if err != nil {
		return false, err
	}

	parts, err := d.db.GetDownloadParts(downloadID)
	if err != nil {
		return false, err
	}

	return !exists && len(parts) == 0, nil
}
