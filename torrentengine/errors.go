package torrentengine

import "errors"

var (
	ErrTorrentNotFound  = errors.New("torrent not found")
	ErrNoTorrentSource  = errors.New("torrent has no metainfo or magnet to resume from")
	ErrNoFilesSelected  = errors.New("select at least one file")
	ErrMetadataNotReady = errors.New("the file list isn't available yet because the torrent's metadata hasn't arrived")
)
