package downloadmanager

import "log/slog"

func (m *Manager) Shutdown() {
	m.shutdownOnce.Do(func() {
		m.shuttingDown.Store(true)
		m.torrentEngine.CloseTorrentEngine()
		m.downloader.Shutdown()

		err := m.db.Close()

		if err != nil {
			slog.Error("failed to close database", "error", err)
		}
	})
}
