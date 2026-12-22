package torrentengine

import (
	"fmt"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/types"
	"github.com/omarSemgey/The-Loader/database"
)

func (e *TorrentEngine) saveFiles(id int64, torrent *torrent.Torrent) error {
	files := torrent.Files()
	rows := make([]database.TorrentFile, 0, len(files))

	for index, file := range files {
		rows = append(rows, database.TorrentFile{TorrentID: id, Index: index, Path: file.DisplayPath(), Size: file.Length(), Selected: true})
	}

	return e.db.SaveTorrentFiles(id, rows)
}

func (e *TorrentEngine) applySelection(id int64, torrent *torrent.Torrent) error {
	rows, err := e.db.GetTorrentFiles(id)
	if err != nil {
		return err
	}

	selected := make(map[int]bool, len(rows))
	for _, row := range rows {
		selected[row.Index] = row.Selected
	}

	for index, file := range torrent.Files() {
		chosen, known := selected[index]

		if !known || chosen {
			file.SetPriority(types.PiecePriorityNormal)
		} else {
			file.SetPriority(types.PiecePriorityNone)
		}
	}

	completed, total := e.progress(id, torrent)
	e.monitor.RegisterDownload(id, completed, total)

	return e.db.SetTorrentTotalSize(id, total)
}

func selectAll(torrent *torrent.Torrent) {
	for _, file := range torrent.Files() {
		file.SetPriority(types.PiecePriorityNormal)
	}
}

func selectedProgress(torrent *torrent.Torrent) (completed, total int64) {
	for _, file := range torrent.Files() {
		if file.Priority() == types.PiecePriorityNone {
			continue
		}

		completed += file.BytesCompleted()
		total += file.Length()
	}

	return completed, total
}

func (e *TorrentEngine) SetSelectedFiles(id int64, selectedIndexes []int) error {
	if len(selectedIndexes) == 0 {
		return ErrNoFilesSelected
	}

	foundTorrent, err := e.loadTorrent(id)
	if err != nil {
		return err
	}

	if foundTorrent.Info() == nil {
		return ErrMetadataNotReady
	}

	fileCount := len(foundTorrent.Files())

	for _, index := range selectedIndexes {
		if index < 0 || index >= fileCount {
			return fmt.Errorf("file index %d does not exist", index)
		}
	}

	err = e.db.SetTorrentFilesSelected(id, selectedIndexes)
	if err != nil {
		return err
	}
	
	err = e.applySelection(id, foundTorrent)
	if err != nil {
		return err
	}
	return e.startTorrent(id, foundTorrent)
}

func (e *TorrentEngine) progress(id int64, t *torrent.Torrent) (completed, total int64) {
    completed, total = selectedProgress(t)
    for _, run := range t.PieceStateRuns() {
        if !run.Hashing && !run.QueuedForHash {
            continue
        }
        if saved, err := e.db.GetTorrent(id); err == nil {
            completed = max(completed, min(saved.DownloadedBytes, total))
        }
        break
    }
    return completed, total
}