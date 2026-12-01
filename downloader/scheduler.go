package downloader

import (
	"context"
	"log/slog"
	"runtime/debug"

	"golang.org/x/sync/semaphore"
)

type scheduler struct {
	semaphore *semaphore.Weighted
}

func newScheduler(maxConcurrentDownloads int) *scheduler {
	return &scheduler{
		semaphore: semaphore.NewWeighted(int64(maxConcurrentDownloads)),
	}
}

func (d *Downloader) scheduleDownload(downloadID int64, newDownload bool) {
	if d.ShuttingDown {
		return
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	d.activeDownloadsMu.Lock()
	defer d.activeDownloadsMu.Unlock()

	_, running := d.activeDownloads[downloadID]
	if running {
		cancel()
		return
	}

	err := d.db.SetDownloadQueued(downloadID)

	if err != nil {
		cancel()
		return
	}


	d.workers.Add(1)

	d.activeDownloads[downloadID] = activeDownload{
		ctx:    ctx,
		cancel: cancel,
		done:   done,
	}

	go func() {
		defer func() {
			d.activeDownloadsMu.Lock()
			download, exists := d.activeDownloads[downloadID]
			if exists &&
				download.done == done {
				delete(d.activeDownloads, downloadID)
			}
			d.activeDownloadsMu.Unlock()

			cancel()
			close(done)
			d.workers.Done()
		}()

		defer func() {
			recovered := recover()

			if recovered != nil {
				slog.Error("download panicked", "id", downloadID, "panic", recovered, "stack", string(debug.Stack()))

				failErr := d.db.SetDownloadFailed(downloadID)

				if failErr != nil {
					slog.Error("mark panicked download as failed", "id", downloadID, "err", failErr)
				} else {
					d.notifyDownloadFinished(downloadID, false)
				}
			}
		}()

		err := d.scheduler.semaphore.Acquire(ctx, 1)

		if err != nil {
			return
		}

		defer d.scheduler.semaphore.Release(1)

		err = d.db.SetDownloadDownloading(downloadID)

		if err != nil {
			slog.Error("mark download as downloading", "id", downloadID, "err", err)
			return
		}

		err = d.runDownload(ctx, downloadID, newDownload)

		if err != nil {
			slog.Error("download failed", "id", downloadID, "err", err)
		}
	}()
}
