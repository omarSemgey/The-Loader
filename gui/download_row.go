package gui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/diamondburned/gotk4/pkg/pango"
)

const (
	mouseButtonPrimary   = 1
	mouseButtonSecondary = 3
)

// stateClasses maps a download state to the CSS class that colors its card.
// Add your own states here; unlisted states keep the neutral look.
var stateClasses = map[string]string{
	"downloading": "state-downloading",
	"paused":      "state-paused",
	"completed":   "state-completed",
	"failed":      "state-failed",
	"error":       "state-failed",
	"queued": "state-queued",
}

type downloadRow struct {
    w     *mainWindow
    info  DownloadInfo
    state string

    row      *gtk.ListBoxRow
    card     *gtk.Box
    name     *gtk.Label
    chip     *gtk.Label
    modeChip *gtk.Label
    meta     *gtk.Label
    progress *gtk.ProgressBar
    toggle   *gtk.Button
    popover  *gtk.Popover
}

func newDownloadRow(w *mainWindow, info DownloadInfo) *downloadRow {
	r := &downloadRow{w: w, info: info}

	r.build()
	r.connectClicks()
	r.update(info)

	return r
}

func (r *downloadRow) build() {
	r.name = gtk.NewLabel("")
	r.name.SetXAlign(0)
	r.name.SetHExpand(true)
	r.name.SetEllipsize(pango.EllipsizeEnd)
	r.name.AddCSSClass("download-name")

	r.toggle = gtk.NewButton()
	r.toggle.AddCSSClass("icon-button")
	r.toggle.ConnectClicked(r.onToggle)

	top := gtk.NewBox(gtk.OrientationHorizontal, 10)
	top.Append(r.name)
	top.Append(r.toggle)

	r.progress = gtk.NewProgressBar()
	r.progress.AddCSSClass("download-progress")

	r.chip = gtk.NewLabel("")
	r.chip.AddCSSClass("state-chip")

	r.modeChip = gtk.NewLabel("")
	r.modeChip.AddCSSClass("mode-chip")

	r.meta = gtk.NewLabel("")
	r.meta.SetXAlign(1)
	r.meta.SetHExpand(true)
	r.meta.AddCSSClass("download-meta")

	bottom := gtk.NewBox(gtk.OrientationHorizontal, 8)
	bottom.Append(r.chip)
	bottom.Append(r.modeChip)
	bottom.Append(r.meta)

	r.card = gtk.NewBox(gtk.OrientationVertical, 10)
	r.card.AddCSSClass("download-card")
	r.card.Append(top)
	r.card.Append(r.progress)
	r.card.Append(bottom)

	r.row = gtk.NewListBoxRow()
	r.row.SetChild(r.card)
	r.row.SetActivatable(false)
	r.row.SetSelectable(false)
	r.row.AddCSSClass("download-row")
}

// connectClicks wires left-click (open a finished download) and right-click (context menu).
func (r *downloadRow) connectClicks() {
	primary := gtk.NewGestureClick()
	primary.SetButton(mouseButtonPrimary)
	primary.ConnectReleased(func(_ int, _, _ float64) {
		if r.state != "completed" {
			return
		}

		runAsync(func() error { return r.w.h.openFile(r.info.Info.ID) }, func(err error) {
			if err != nil {
				r.w.status.failed("Could not open file", err)
			}
		})
	})
	r.row.AddController(gtk.BaseEventController(primary))

	menu := r.buildMenu()

	secondary := gtk.NewGestureClick()
	secondary.SetButton(mouseButtonSecondary)
	secondary.ConnectPressed(func(_ int, _, _ float64) { menu.Popup() })
	r.row.AddController(gtk.BaseEventController(secondary))
}

func (r *downloadRow) buildMenu() *gtk.Popover {
	h, status := r.w.h, r.w.status

	popover, menu := newMenuPopover(r.row)
	r.popover = popover

	add := func(label string, run func()) *gtk.Button {
		item := newMenuItem(label, func() {
			popover.Popdown()
			run()
		})
		menu.Append(item)

		return item
	}

	action := func(label, okMessage string, work func() error) *gtk.Button {
		return add(label, func() { r.runAction(work, okMessage) })
	}

	action("Retry", "Retry requested", func() error { return h.retry(r.info.Info.ID) })

	add("Restart", func() {
		status.info("Restarting download...")

		runAsync(func() error {
			_, err := h.restart(r.info.Info.ID)
			return err
		}, func(err error) {
			status.report(err, "Could not restart download", "Download restarted")
		})
	})

	add("Update download URL", func() { showUpdateURLDialog(r.w.window, r.info, h.updateURL, status) })
	action("Open downloaded file", "Opening downloaded file", func() error { return h.openFile(r.info.Info.ID) })
	action("Open download directory", "Opening download directory", func() error { return h.openDirectory(r.info.Info.ID) })

	menu.Append(gtk.NewSeparator(gtk.OrientationHorizontal))

	action("Remove From List", "Download deleted", func() error { return h.remove(r.info.Info.ID) })
	action("Delete file", "Downloaded file and download deleted", func() error { return h.deleteFile(r.info.Info.ID) }).AddCSSClass("destructive")

	return popover
}

func (r *downloadRow) onToggle() {
	r.toggle.SetSensitive(false)

	runAsync(func() error { return r.w.h.toggle(r.info.Info.ID) }, func(err error) {
		r.toggle.SetSensitive(true)

		if err != nil {
			r.w.status.failed("Could not change download state", err)
			return
		}

		r.w.status.clear()
	})
}

func (r *downloadRow) runAction(work func() error, okMessage string) {
	r.w.status.clear()

	runAsync(work, func(err error) { r.w.status.report(err, "Action failed", okMessage) })
}

// update refreshes the card from the latest download info.
func (r *downloadRow) update(info DownloadInfo) {
	r.info = info

	r.name.SetText(filepath.Base(info.Info.FilePath))
	r.chip.SetText(strings.ToUpper(string(info.Info.State)))

	percent := min(max(info.Progress, 0), 100)
	r.progress.SetFraction(percent / 100)

	meta := fmt.Sprintf(
		"%.1f%%  ·  %s / %s",
		percent,
		formatBytes(info.DownloadedBytes),
		formatBytes(info.Info.FileSize),
	)

	if string(info.Info.State) == "downloading" {
		meta += "  ·  " + formatSpeed(info.Speed)
	}

	r.meta.SetText(meta)

	state := string(info.Info.State)
	if state != r.state {
		r.applyState(state)
	}

	if info.Info.RangeSupported {
		r.modeChip.SetText("CHUNKED")
	} else {
		r.modeChip.SetText("SEQUENTIAL")
	}

}

// applyState runs only when the state changes: it swaps the state class and the pause/resume button.
func (r *downloadRow) applyState(state string) {
	if class, ok := stateClasses[r.state]; ok {
		r.card.RemoveCSSClass(class)
	}

	if class, ok := stateClasses[state]; ok {
		r.card.AddCSSClass(class)
	}

	r.state = state

	switch state {
	case "downloading":
		r.toggle.SetIconName("media-playback-pause-symbolic")
		r.toggle.SetTooltipText("Pause download")
		r.toggle.SetVisible(true)
	case "paused":
		r.toggle.SetIconName("media-playback-start-symbolic")
		r.toggle.SetTooltipText("Resume download")
		r.toggle.SetVisible(true)
	default:
		r.toggle.SetVisible(false)
	}
}

// dispose must run before the row is removed: the popover is parented manually.
func (r *downloadRow) dispose() {
	r.popover.Unparent()
}
