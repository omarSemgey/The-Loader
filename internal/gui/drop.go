package gui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	coreglib "github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

func (w *mainWindow) installDropTarget() {
	actions := gdk.ActionCopy | gdk.ActionMove | gdk.ActionLink

	target := gtk.NewDropTarget(gdk.GTypeFileList, actions)
	target.SetGTypes([]coreglib.Type{gdk.GTypeFileList, gio.GTypeFile})

	target.ConnectEnter(func(_, _ float64) gdk.DragAction {
		fmt.Fprintln(os.Stderr, "drag entered the window") // debug only
		return gdk.ActionCopy
	})

	target.ConnectDrop(func(value *coreglib.Value, _, _ float64) bool {
		var paths []string

		switch dropped := value.GoValue().(type) {
		case *gdk.FileList:
			for _, file := range dropped.Files() {
				paths = append(paths, file.Path())
			}
		case *gio.File:
			paths = append(paths, dropped.Path())
		default:
			fmt.Fprintf(os.Stderr, "drop received an unexpected type: %T\n", dropped)
			return false
		}

		w.addTorrentFiles(paths)

		return true
	})

	w.window.AddController(gtk.BaseEventController(target))
}
func (w *mainWindow) addTorrentFiles(paths []string) {
	var torrentPaths []string

	for _, path := range paths {
		if strings.EqualFold(filepath.Ext(path), ".torrent") {
			torrentPaths = append(torrentPaths, path)
		}
	}

	if len(torrentPaths) == 0 {
		w.status.show("Only .torrent files can be dropped here", true)
		return
	}

	w.status.info("Adding torrent...")

	runAsync(func() error {
		var failures []error

		for _, path := range torrentPaths {
			err := w.addTorrentFile(path)
			if err != nil {
				failures = append(failures, fmt.Errorf("%s: %w", filepath.Base(path), err))
			}
		}

		return errors.Join(failures...)
	}, func(err error) {
		if err != nil {
			w.status.failed("Could not add torrent", err)
		} else {
			w.status.clear()
		}

		w.refresh()
	})
}

func (w *mainWindow) addTorrentFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = w.h.AddTorrentFile(file)

	return err
}
