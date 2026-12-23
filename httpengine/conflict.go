package httpengine

import "errors"

type FileConflictResolution int

const (
	FileConflictOverwrite FileConflictResolution = iota
	FileConflictKeepBoth
	FileConflictCancel
)

var ErrCancelledByUser = errors.New("download cancelled by user")

type FileConflictHandler func(filePath string) FileConflictResolution

func (d *Engine) SetFileConflictHandler(handler FileConflictHandler) {
	d.onFileConflict = handler
}
