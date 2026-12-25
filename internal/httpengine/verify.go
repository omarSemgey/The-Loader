package httpengine

import (
	"fmt"
	"os"
)

func (d *Engine) verifyChunkDownloadFinishedSuccessfully(downloadID int64) error {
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

func (d *Engine) verifySequentialDownloadFinishedSuccessfully(downloadID int64) error {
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
