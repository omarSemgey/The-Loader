package httpengine

type DownloadFinishedCallback func(downloadID int64, completed bool)

func (d *Engine) SetDownloadFinishedCallback(callback DownloadFinishedCallback) {
	d.onDownloadFinished = callback
}

func (d *Engine) notifyDownloadFinished(downloadID int64, completed bool) {
	if d.onDownloadFinished != nil {
		d.onDownloadFinished(downloadID, completed)
	}
}
