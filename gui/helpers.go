package gui

import (
	"fmt"
	"time"

	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

const statusTimeout = 6 * time.Second

// onUI schedules fn on the GTK main loop. Safe to call from any goroutine.
func onUI(fn func()) {
	glib.IdleAdd(func() bool {
		fn()
		return false
	})
}

// runAsync runs work on a goroutine and hands its error to done on the UI thread.
func runAsync(work func() error, done func(error)) {
	go func() {
		err := work()
		onUI(func() { done(err) })
	}()
}

// statusBar is a banner that shows one message at a time and hides itself after a while.
// Only touch it from the UI thread.
type statusBar struct {
	label      *gtk.Label
	generation int
}

func newStatusBar() *statusBar {
	label := gtk.NewLabel("")
	label.SetXAlign(0.5)
	label.SetHAlign(gtk.AlignCenter)
	label.SetWrap(true)
	label.SetMaxWidthChars(75)
	label.SetVisible(false)
	label.AddCSSClass("status-banner")

	return &statusBar{label: label}
}

func (s *statusBar) info(text string) { s.show(text, false) }

func (s *statusBar) clear() { s.show("", false) }

func (s *statusBar) failed(prefix string, err error) { s.show(prefix+": "+err.Error(), true) }

// report shows okMessage on success, or "<failPrefix>: <err>" on failure.
func (s *statusBar) report(err error, failPrefix, okMessage string) {
	if err != nil {
		s.failed(failPrefix, err)
		return
	}

	s.info(okMessage)
}

func (s *statusBar) show(text string, isError bool) {
	s.generation++
	generation := s.generation

	s.label.SetText(text)
	s.label.SetVisible(text != "")

	if isError {
		s.label.AddCSSClass("is-error")
	} else {
		s.label.RemoveCSSClass("is-error")
	}

	if text == "" {
		return
	}

	time.AfterFunc(statusTimeout, func() {
		onUI(func() {
			if s.generation == generation {
				s.clear()
			}
		})
	})
}

// newMenuPopover returns a popover (parented to parent) and the vertical box that holds its items.
func newMenuPopover(parent gtk.Widgetter) (*gtk.Popover, *gtk.Box) {
	menu := gtk.NewBox(gtk.OrientationVertical, 2)

	popover := gtk.NewPopover()
	popover.SetChild(menu)
	popover.SetParent(parent)

	return popover, menu
}

// newMenuItem builds a flat, left-aligned popover entry.
func newMenuItem(label string, onClick func()) *gtk.Button {
	text := gtk.NewLabel(label)
	text.SetXAlign(0)

	item := gtk.NewButton()
	item.SetChild(text)
	item.AddCSSClass("menu-item")
	item.ConnectClicked(onClick)

	return item
}

func formatMaxDownloadSpeed(bytesPerSecond int64) string {
	if bytesPerSecond <= 0 {
		return "Unlimited"
	}

	return formatSpeed(bytesPerSecond)
}

func formatSpeed(bytesPerSecond int64) string {
	switch {
	case bytesPerSecond >= 1024*1024:
		return fmt.Sprintf("%.2f MB/s", float64(bytesPerSecond)/(1024*1024))
	case bytesPerSecond >= 1024:
		return fmt.Sprintf("%.2f KB/s", float64(bytesPerSecond)/1024)
	default:
		return fmt.Sprintf("%d B/s", bytesPerSecond)
	}
}

func formatBytes(bytes int64) string {
	switch {
	case bytes >= 1024*1024*1024*1024:
		return fmt.Sprintf("%.2f TB", float64(bytes)/(1024*1024*1024*1024))
	case bytes >= 1024*1024*1024:
		return fmt.Sprintf("%.2f GB", float64(bytes)/(1024*1024*1024))
	case bytes >= 1024*1024:
		return fmt.Sprintf("%.2f MB", float64(bytes)/(1024*1024))
	case bytes >= 1024:
		return fmt.Sprintf("%.2f KB", float64(bytes)/1024)
	case bytes < 0:
		return fmt.Sprintf("unknown")
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func formatETA(eta time.Duration) string {
    if eta < 0 {
        eta = 0
    }

    seconds := int64(eta.Seconds())

    weeks := seconds / (7 * 24 * 3600)
    days := (seconds % (7 * 24 * 3600)) / (24 * 3600)
    hours := (seconds % (24 * 3600)) / 3600
    minutes := (seconds % 3600) / 60
    remainingSeconds := seconds % 60

    switch {
    case weeks > 0:
        return fmt.Sprintf("%dw %dd left", weeks, days)
    case days > 0:
        return fmt.Sprintf("%dd %dh left", days, hours)
    case hours > 0:
        return fmt.Sprintf("%dh %dm left", hours, minutes)
    case minutes > 0:
        return fmt.Sprintf("%dm %ds left", minutes, remainingSeconds)
    default:
        return fmt.Sprintf("%ds left", remainingSeconds)
    }
}