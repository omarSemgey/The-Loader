package downloader

func (d *Downloader) Shutdown() {
	d.activeDownloadsMu.Lock()

	d.ShuttingDown = true

	for _, download := range d.activeDownloads {
		download.cancel()
	}

	d.activeDownloadsMu.Unlock()

	d.workers.Wait()

	d.client.CloseIdleConnections()
}
