package downloadmanager

import "github.com/omarSemgey/The-Loader/internal/database"

type TorrentFile = database.TorrentFile

func (m *Manager) GetTorrentFiles(torrentID int64) (string, []TorrentFile, error) {
	if m.shuttingDown.Load() {
		return "", nil, nil
	}

	torrent, err := m.db.GetTorrent(torrentID)
	if err != nil {
		return "", nil, err
	}

	files, err := m.db.GetTorrentFiles(torrentID)
	if err != nil {
		return "", nil, err
	}

	return torrent.Name, files, nil
}

func (m *Manager) GetTorrentMagnet(torrentID int64) (string, error) {
	if m.shuttingDown.Load() {
		return "", nil
	}

	return m.torrentEngine.MagnetURI(torrentID)
}

func (m *Manager) SetTorrentFiles(torrentID int64, selectedIndexes []int, start bool) error {
	if m.shuttingDown.Load() {
		return nil
	}

	err := m.torrentEngine.SetSelectedFiles(torrentID, selectedIndexes)
	if err != nil {
		return err
	}

	if start {
		return m.torrentEngine.Resume(torrentID)
	}

	return nil
}
