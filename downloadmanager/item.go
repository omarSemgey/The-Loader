package downloadmanager

type DownloadKind int

const (
	KindHTTP DownloadKind = iota
	KindTorrent
)

type DownloadRef struct {
	Kind DownloadKind
	ID   int64
}

func (m *Manager) ToggleItem(ref DownloadRef) error {
	if m.shuttingDown.Load() {
		return nil
	}

	if ref.Kind == KindTorrent {
		return m.toggleTorrent(ref.ID)
	}

	return m.ToggleDownload(ref.ID)
}

func (m *Manager) RetryItem(ref DownloadRef) error {
	if m.shuttingDown.Load() {
		return nil
	}

	if ref.Kind == KindTorrent {
		return m.RetryTorrent(ref.ID)
	}

	return m.RetryDownload(ref.ID)
}

func (m *Manager) RemoveItem(ref DownloadRef) error {
	if ref.Kind == KindTorrent {
		return m.DeleteTorrent(ref.ID)
	}

	return m.DeleteDownload(ref.ID)
}

func (m *Manager) DeleteItemFiles(ref DownloadRef) error {
	if ref.Kind == KindTorrent {
		return m.DeleteTorrentFile(ref.ID)
	}

	return m.DeleteFile(ref.ID)
}

func (m *Manager) OpenItem(ref DownloadRef) error {
	if ref.Kind == KindTorrent {
		return m.openTorrent(ref.ID)
	}

	return m.OpenFile(ref.ID)
}

func (m *Manager) OpenItemDirectory(ref DownloadRef) error {
	if ref.Kind == KindTorrent {
		return m.openTorrentDirectory()
	}

	return m.OpenDownloadDirectory(ref.ID)
}
