
package downloader

type FileConflictResolution int

const (
	FileConflictOverwrite FileConflictResolution = iota
	FileConflictKeepBoth
	FileConflictCancel
)

type FileConflictHandler func(filePath string) FileConflictResolution

func (d *Downloader) SetFileConflictHandler(handler FileConflictHandler) {
	d.onFileConflict = handler
}