package gui

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

const (
	filterAll    = "All downloads"
	graphSamples = 60
	graphHeight  = 38
)

var filters = []struct {
	name, icon string
	states     []string
}{
	{filterAll, "view-list-symbolic", nil},
	{"Active", "folder-download-symbolic", []string{"downloading", "queued"}},
	{"Paused", "media-playback-pause-symbolic", []string{"paused"}},
	{"Completed", "object-select-symbolic", []string{"completed"}},
	{"Failed", "dialog-warning-symbolic", []string{"failed", "error"}},
}

func matchesFilter(name, state string) bool {
	for _, filter := range filters {
		if filter.name == name {
			return filter.states == nil || slices.Contains(filter.states, state)
		}
	}

	return false
}

// Linux has no visible title bar; macOS and Windows keep one for their window buttons.
func buildTitlebar() gtk.Widgetter {
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		return gtk.NewHeaderBar()
	}

	hidden := gtk.NewBox(gtk.OrientationHorizontal, 0)
	hidden.SetVisible(false)

	return hidden
}

func navContent(icon, text string, count *gtk.Label) *gtk.Box {
	label := gtk.NewLabel(text)
	label.SetXAlign(0)
	label.SetHExpand(true)

	content := gtk.NewBox(gtk.OrientationHorizontal, 12)
	content.Append(gtk.NewImageFromIconName(icon))
	content.Append(label)
	if count != nil {
		content.Append(count)
	}

	return content
}

func (w *mainWindow) buildSidebar() *gtk.WindowHandle {
	sidebar := gtk.NewBox(gtk.OrientationVertical, 4)
	sidebar.AddCSSClass("sidebar")
	sidebar.SetSizeRequest(210, -1)

	brand := gtk.NewLabel("The Loader")
	brand.SetXAlign(0)
	brand.AddCSSClass("brand")
	sidebar.Append(brand)

	for _, filter := range filters {
		name := filter.name
		count := gtk.NewLabel("")
		count.AddCSSClass("nav-count")

		button := gtk.NewButton()
		button.SetChild(navContent(filter.icon, name, count))
		button.AddCSSClass("nav")
		button.ConnectClicked(func() { w.selectFilter(name) })

		w.navButtons[name], w.counts[name] = button, count
		sidebar.Append(button)
	}

	spacer := gtk.NewBox(gtk.OrientationVertical, 0)
	spacer.SetVExpand(true)
	sidebar.Append(spacer)

	w.profileButton = gtk.NewButtonWithLabel("Loading speed profile...")
	w.profileButton.AddCSSClass("profile-button")
	w.profileButton.ConnectClicked(w.showProfileMenu)
	w.profilePopover = gtk.NewPopover()
	w.profilePopover.SetParent(w.profileButton)
	sidebar.Append(w.profileButton)

	w.settingsButton = gtk.NewButton()
	w.settingsButton.SetChild(navContent("emblem-system-symbolic", "Settings", nil))
	w.settingsButton.AddCSSClass("nav")
	w.settingsButton.ConnectClicked(w.openSettings)
	sidebar.Append(w.settingsButton)

	handle := gtk.NewWindowHandle()
	handle.SetChild(sidebar)

	return handle
}

func (w *mainWindow) selectFilter(name string) {
	w.filter = name
	w.updateEmptyState()
	w.showPage(pageDownloads)

	for _, row := range w.rows {
		row.row.SetVisible(matchesFilter(name, row.state))
	}
}

func (w *mainWindow) markNav(page string) {
	for name, button := range w.navButtons {
		button.RemoveCSSClass("is-active")
		if page == pageDownloads && name == w.filter {
			button.AddCSSClass("is-active")
		}
	}

	w.settingsButton.RemoveCSSClass("is-active")
	if page == pageSettings {
		w.settingsButton.AddCSSClass("is-active")
	}
}

func (w *mainWindow) buildSpeedPanel() *gtk.Box {
	w.speedValue = gtk.NewLabel("0 B/s")
	w.speedValue.SetXAlign(0)
	w.speedValue.AddCSSClass("speed-value")

	w.speedCaption = gtk.NewLabel("Nothing downloading")
	w.speedCaption.SetXAlign(0)
	w.speedCaption.AddCSSClass("speed-caption")

	text := gtk.NewBox(gtk.OrientationVertical, 0)
	text.SetSizeRequest(165, -1)
	text.SetVAlign(gtk.AlignCenter)
	text.Append(w.speedValue)
	text.Append(w.speedCaption)

	graph := gtk.NewBox(gtk.OrientationHorizontal, 2)
	graph.SetHomogeneous(true)
	graph.SetHExpand(true)
	graph.SetSizeRequest(-1, graphHeight)

	w.history = make([]int64, graphSamples)
	for range graphSamples {
		bar := gtk.NewBox(gtk.OrientationVertical, 0)
		bar.SetVAlign(gtk.AlignEnd)
		bar.SetSizeRequest(2, 2)
		bar.AddCSSClass("speed-bar")
		w.bars = append(w.bars, bar)
		graph.Append(bar)
	}

	panel := gtk.NewBox(gtk.OrientationHorizontal, 20)
	panel.AddCSSClass("speed-panel")
	panel.Append(text)
	panel.Append(graph)

	return panel
}

func (w *mainWindow) updateOverview(downloads []DownloadInfo) {
	active, total := 0, int64(0)
	for _, download := range downloads {
		if string(download.State) == "downloading" {
			active++
			total += download.Speed
		}
	}

	w.speedValue.SetText(formatSpeed(total))
	switch active {
	case 0:
		w.speedCaption.SetText("Nothing downloading")
	case 1:
		w.speedCaption.SetText("1 active download")
	default:
		w.speedCaption.SetText(fmt.Sprintf("%d active downloads", active))
	}

	w.history = append(w.history[1:], total)
	peak := max(slices.Max(w.history), 1)
	for i, speed := range w.history {
		w.bars[i].SetSizeRequest(2, max(2, int(speed*graphHeight/peak)))
	}

	for _, filter := range filters {
		count := 0
		for _, download := range downloads {
			if matchesFilter(filter.name, string(download.State)) {
				count++
			}
		}
		w.counts[filter.name].SetText(fmt.Sprint(count))
	}
}

func (w *mainWindow) buildEmptyState() *gtk.Box {
	icon := gtk.NewImageFromIconName("folder-download-symbolic")
	icon.SetPixelSize(56)

	w.emptyTitle = gtk.NewLabel("")
	w.emptyTitle.AddCSSClass("empty-title")
	w.emptyHint = gtk.NewLabel("Paste a link above to start your first download.")
	w.updateEmptyState()

	empty := gtk.NewBox(gtk.OrientationVertical, 8)
	empty.SetVAlign(gtk.AlignCenter)
	empty.AddCSSClass("empty-state")
	empty.Append(icon)
	empty.Append(w.emptyTitle)
	empty.Append(w.emptyHint)

	return empty
}

func (w *mainWindow) updateEmptyState() {
	title := "No downloads yet"
	if w.filter != filterAll {
		title = "No " + strings.ToLower(w.filter) + " downloads"
	}

	w.emptyTitle.SetText(title)
	w.emptyHint.SetVisible(w.filter == filterAll)
}
