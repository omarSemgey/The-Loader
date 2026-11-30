package gui

import (
	"fmt"
	"strings"
	"sync"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/omarSemgey/The-Loader/downloader"
	"github.com/omarSemgey/The-Loader/downloadmanager"
)

// newDialogWindow creates a modal window over parent and returns it with its content box.
func newDialogWindow(parent *gtk.ApplicationWindow, title string, width int) (*gtk.Window, *gtk.Box) {
	dialog := gtk.NewWindow()
	dialog.SetTitle(title)
	dialog.SetTransientFor(&parent.Window)
	dialog.SetModal(true)
	dialog.SetDefaultSize(width, -1)

	content := gtk.NewBox(gtk.OrientationVertical, 14)
	content.AddCSSClass("dialog-content")
	dialog.SetChild(content)

	return dialog, content
}

func newButtonRow(buttons ...*gtk.Button) *gtk.Box {
	row := gtk.NewBox(gtk.OrientationHorizontal, 8)
	row.SetHAlign(gtk.AlignEnd)

	for _, button := range buttons {
		row.Append(button)
	}

	return row
}

func newDialogLabel(text, class string) *gtk.Label {
	label := gtk.NewLabel(text)
	label.SetXAlign(0)
	label.SetWrap(true)
	label.AddCSSClass(class)

	return label
}

func showUpdateURLDialog(parent *gtk.ApplicationWindow, info DownloadInfo, onUpdateURL func(int64, string) error, status *statusBar) {
	dialog, content := newDialogWindow(parent, "Update Download URL", 520)
	dialogStatus := newStatusBar()

	urlEntry := gtk.NewEntry()
	urlEntry.SetText(info.Info.URL)
	urlEntry.AddCSSClass("field")

	cancelButton := gtk.NewButtonWithLabel("Cancel")
	cancelButton.AddCSSClass("tonal-action")

	updateButton := gtk.NewButtonWithLabel("Update")
	updateButton.AddCSSClass("primary-action")

	content.Append(newDialogLabel("Update download URL", "section-title"))
	content.Append(newDialogLabel("Enter the new URL for this download.", "dim-label"))
	content.Append(urlEntry)
	content.Append(dialogStatus.label)
	content.Append(newButtonRow(cancelButton, updateButton))

	cancelButton.ConnectClicked(dialog.Close)

	updateURL := func() {
		newURL := strings.TrimSpace(urlEntry.Text())

		if newURL == "" {
			dialogStatus.show("URL cannot be empty", true)
			return
		}

		if newURL == info.Info.URL {
			dialog.Close()
			return
		}

		updateButton.SetSensitive(false)
		cancelButton.SetSensitive(false)
		dialogStatus.info("Updating download URL...")

		runAsync(func() error { return onUpdateURL(info.Info.ID, newURL) }, func(err error) {
			updateButton.SetSensitive(true)
			cancelButton.SetSensitive(true)

			if err != nil {
				dialogStatus.failed("Could not update URL", err)
				return
			}

			status.info("Download URL updated")
			dialog.Close()
		})
	}

	updateButton.ConnectClicked(updateURL)
	urlEntry.ConnectActivate(updateURL)

	dialog.Present()
}

func showFileConflictDialog(parent *gtk.ApplicationWindow, request downloadmanager.FileConflictRequest) {
	dialog, content := newDialogWindow(parent, "File already exists", 440)

	var responseOnce sync.Once

	respond := func(resolution downloader.FileConflictResolution) {
		responseOnce.Do(func() { request.Response <- resolution })
	}

	choice := func(label, class string, resolution downloader.FileConflictResolution) *gtk.Button {
		button := gtk.NewButtonWithLabel(label)
		button.AddCSSClass(class)
		button.ConnectClicked(func() {
			respond(resolution)
			dialog.Close()
		})

		return button
	}

	message := fmt.Sprintf("%q already exists. What would you like to do?", request.FileName)

	content.Append(newDialogLabel("File already exists", "section-title"))
	content.Append(newDialogLabel(message, "dim-label"))
	content.Append(newButtonRow(
		choice("Cancel", "tonal-action", downloader.FileConflictCancel),
		choice("Overwrite", "danger-action", downloader.FileConflictOverwrite),
		choice("Keep Both", "primary-action", downloader.FileConflictKeepBoth),
	))

	// Closing the window any other way counts as cancelling.
	dialog.ConnectCloseRequest(func() bool {
		respond(downloader.FileConflictCancel)
		return false
	})

	dialog.Present()
}
