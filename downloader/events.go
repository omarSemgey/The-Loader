package downloader

type DownloadFinishedCallback func(downloadID int64, completed bool)

func (d *Downloader) SetDownloadFinishedCallback(callback DownloadFinishedCallback) {
	d.onDownloadFinished = callback
}

func (d *Downloader) notifyDownloadFinished(downloadID int64, completed bool) {
	if d.onDownloadFinished != nil {
		d.onDownloadFinished(downloadID, completed)
	}
}
