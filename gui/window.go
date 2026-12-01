package gui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"sync/atomic"
	"time"

	"deedles.dev/tray"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/omarSemgey/The-Loader/downloader"
	"github.com/omarSemgey/The-Loader/downloadmanager"
)

const (
	pageDownloads   = "downloads"
	pageSettings    = "settings"
	refreshInterval = 500 * time.Millisecond
)

type mainWindow struct {
	app      *gtk.Application
	window   *gtk.ApplicationWindow
	trayItem *tray.Item // nil when no system tray is available
	h        *handlers

	// Header bar
	title          *gtk.Label
	backButton     *gtk.Button
	settingsButton *gtk.Button
	profileButton  *gtk.Button
	profilePopover *gtk.Popover

	// Pages
	stack          *gtk.Stack
	settingsScroll *gtk.ScrolledWindow
	status         *statusBar // downloads page
	settingsStatus *statusBar

	// Downloads page
	urlEntry  *gtk.Entry
	addButton *gtk.Button
	list      *gtk.ListBox
	rows      map[int64]*downloadRow

	refreshing atomic.Bool
	loadFailed bool
}

func newMainWindow(
	ctx context.Context,
	app *gtk.Application,
	h *handlers,
	trayIcon image.Image,
	events <-chan downloadmanager.DownloadEvent,
	conflicts <-chan downloadmanager.FileConflictRequest,
	startMinimized bool,
) *mainWindow {
	themeOnce.Do(applyTheme)

	w := &mainWindow{
		app:            app,
		h:              h,
		status:         newStatusBar(),
		settingsStatus: newStatusBar(),
		rows:           make(map[int64]*downloadRow),
	}

	w.window = gtk.NewApplicationWindow(app)
	w.window.SetTitle("The Loader")
	w.window.SetDefaultSize(850, 650)
	w.window.SetTitlebar(w.buildHeader())
	w.window.SetChild(w.buildPages())

	w.trayItem = newTray(trayIcon, w, app.Quit)
	w.window.ConnectCloseRequest(func() bool {
		if w.trayItem == nil {
			return false
		}

		w.window.SetVisible(false)
		return true
	})

	w.updateProfileButton()
	w.refresh()

	go w.refreshLoop(ctx)
	w.listen(ctx, events, conflicts)

	if !startMinimized || w.trayItem == nil {
		w.window.Present()
	}

	return w
}

// ---------- Header ----------

func (w *mainWindow) buildHeader() *gtk.HeaderBar {
	w.title = gtk.NewLabel("The Loader")
	w.title.AddCSSClass("header-title")

	w.backButton = gtk.NewButtonFromIconName("go-previous-symbolic")
	w.backButton.SetTooltipText("Back to downloads")
	w.backButton.SetVisible(false)
	w.backButton.AddCSSClass("icon-button")
	w.backButton.ConnectClicked(func() { w.showPage(pageDownloads) })

	w.settingsButton = gtk.NewButtonFromIconName("emblem-system-symbolic")
	w.settingsButton.SetTooltipText("Settings")
	w.settingsButton.AddCSSClass("icon-button")
	w.settingsButton.ConnectClicked(w.openSettings)

	w.profileButton = gtk.NewButtonWithLabel("Loading speed profile...")
	w.profileButton.AddCSSClass("profile-button")
	w.profileButton.ConnectClicked(w.showProfileMenu)

	w.profilePopover = gtk.NewPopover()
	w.profilePopover.SetParent(w.profileButton)

	header := gtk.NewHeaderBar()
	header.SetShowTitleButtons(false)
	header.SetTitleWidget(w.title)
	header.PackStart(w.backButton)
	header.PackStart(w.profileButton)
	header.PackEnd(w.settingsButton)


	w.settingsButton.SetVAlign(gtk.AlignCenter)
	w.profileButton.SetVAlign(gtk.AlignCenter)
	w.backButton.SetVAlign(gtk.AlignCenter)

	return header
}

func (w *mainWindow) speedProfiles() []SpeedProfile {
	config := w.h.getConfig()
	profiles := make([]SpeedProfile, 0, len(config.SpeedProfiles))

	for _, profile := range config.SpeedProfiles {
		profiles = append(profiles, SpeedProfile{
			ID:               profile.ID,
			Name:             profile.Name,
			MaxDownloadSpeed: profile.MaxDownloadSpeed,
			Selected:         profile.Selected,
		})
	}

	return profiles
}

func (w *mainWindow) updateProfileButton() {
	for _, profile := range w.speedProfiles() {
		if profile.Selected {
			w.profileButton.SetLabel(fmt.Sprintf("%s  ·  %s", profile.Name, formatMaxDownloadSpeed(profile.MaxDownloadSpeed)))
			return
		}
	}

	w.profileButton.SetLabel("No speed profile selected")
}

func (w *mainWindow) showProfileMenu() {
	menu := gtk.NewBox(gtk.OrientationVertical, 2)
	profiles := w.speedProfiles()

	if len(profiles) == 0 {
		empty := gtk.NewLabel("No speed profiles available")
		empty.SetXAlign(0)
		empty.AddCSSClass("dim-label")
		empty.AddCSSClass("menu-empty")
		menu.Append(empty)
	}

	for _, profile := range profiles {
		menu.Append(w.newProfileItem(profile))
	}

	w.profilePopover.SetChild(menu)
	w.profilePopover.Popup()
}

// newProfileItem builds a menu entry: check mark (kept as a blank column when unselected), name, speed.
func (w *mainWindow) newProfileItem(profile SpeedProfile) *gtk.Button {
	check := gtk.NewImageFromIconName("object-select-symbolic")
	if !profile.Selected {
		check.SetOpacity(0)
	}

	name := gtk.NewLabel(profile.Name)
	name.SetXAlign(0)
	name.SetHExpand(true)

	speed := gtk.NewLabel(formatMaxDownloadSpeed(profile.MaxDownloadSpeed))
	speed.AddCSSClass("dim-label")

	content := gtk.NewBox(gtk.OrientationHorizontal, 12)
	content.Append(check)
	content.Append(name)
	content.Append(speed)

	item := gtk.NewButton()
	item.SetChild(content)
	item.AddCSSClass("menu-item")
	item.ConnectClicked(func() { w.selectSpeedProfile(profile.ID) })

	return item
}

func (w *mainWindow) selectSpeedProfile(id int64) {
    w.profilePopover.Popdown()
    w.profileButton.SetSensitive(false)

    runAsync(func() error {
        return w.h.selectSpeedProfile(id)
    }, func(err error) {
        w.profileButton.SetSensitive(true)

        if err != nil {
            w.status.failed("Could not change speed profile", err)
            return
        }

        w.updateProfileButton()
    })
}

// ---------- Pages ----------

func (w *mainWindow) buildPages() *gtk.Stack {
	w.stack = gtk.NewStack()
	w.stack.SetTransitionType(gtk.StackTransitionTypeCrossfade)
	w.stack.AddCSSClass("page")
	w.stack.AddNamed(w.buildDownloadsPage(), pageDownloads)
	w.stack.AddNamed(w.buildSettingsPage(), pageSettings)

	return w.stack
}

func (w *mainWindow) buildDownloadsPage() *gtk.Box {
	w.urlEntry = gtk.NewEntry()
	w.urlEntry.SetPlaceholderText("Paste a download URL...")
	w.urlEntry.SetHExpand(true)
	w.urlEntry.ConnectActivate(w.addDownload)

	w.addButton = gtk.NewButtonWithLabel("Add Download")
	w.addButton.AddCSSClass("primary-action")
	w.addButton.ConnectClicked(w.addDownload)

	input := gtk.NewBox(gtk.OrientationHorizontal, 8)
	input.AddCSSClass("input-card")
	input.Append(w.urlEntry)
	input.Append(w.addButton)

	heading := gtk.NewLabel("Downloads")
	heading.SetXAlign(0)
	heading.AddCSSClass("section-title")

	w.list = gtk.NewListBox()
	w.list.SetSelectionMode(gtk.SelectionNone)
	w.list.SetPlaceholder(newEmptyState())
	w.list.AddCSSClass("download-list")

	scroll := gtk.NewScrolledWindow()
	scroll.SetVExpand(true)
	scroll.SetPolicy(gtk.PolicyNever, gtk.PolicyAutomatic)
	scroll.SetChild(w.list)

	page := gtk.NewBox(gtk.OrientationVertical, 14)
	page.Append(input)
	page.Append(w.status.label)
	page.Append(heading)
	page.Append(scroll)

	return page
}

func newEmptyState() *gtk.Box {
	icon := gtk.NewImageFromIconName("folder-download-symbolic")
	icon.SetPixelSize(56)

	title := gtk.NewLabel("No downloads yet")
	title.AddCSSClass("empty-title")

	hint := gtk.NewLabel("Paste a link above to start your first download.")

	empty := gtk.NewBox(gtk.OrientationVertical, 8)
	empty.SetVAlign(gtk.AlignCenter)
	empty.AddCSSClass("empty-state")
	empty.Append(icon)
	empty.Append(title)
	empty.Append(hint)

	return empty
}

func (w *mainWindow) buildSettingsPage() *gtk.Box {
	w.settingsScroll = gtk.NewScrolledWindow()
	w.settingsScroll.SetVExpand(true)
	w.settingsScroll.SetPolicy(gtk.PolicyNever, gtk.PolicyAutomatic)

	page := gtk.NewBox(gtk.OrientationVertical, 12)
	page.Append(w.settingsStatus.label)
	page.Append(w.settingsScroll)

	return page
}

func (w *mainWindow) openSettings() {
	w.settingsStatus.clear()
	w.settingsScroll.SetChild(newSettingsPage(w.h, w.settingsStatus))
	w.showPage(pageSettings)
}

// showPage switches the stack and adjusts the header bar to match.
func (w *mainWindow) showPage(name string) {
	onSettings := name == pageSettings

	w.stack.SetVisibleChildName(name)
	w.backButton.SetVisible(onSettings)
	w.profileButton.SetVisible(!onSettings)
	w.settingsButton.SetVisible(!onSettings)

	if onSettings {
		w.title.SetText("Settings")
	} else {
		w.title.SetText("The Loader")
	}
}

// ---------- Downloads ----------

func (w *mainWindow) addDownload() {
	url := strings.TrimSpace(w.urlEntry.Text())
	if url == "" {
		return
	}

	w.setInputEnabled(false)
	w.status.info("Adding download...")

	runAsync(func() error {
		_, err := w.h.add(url)
		return err
	}, func(err error) {
		w.setInputEnabled(true)

		
		if err != nil {
			if errors.Is(err, downloader.ErrCancelledByUser) {
				w.status.clear();
				return 
			}
			w.status.failed("Failed to add download", err)
			return
		}

		w.urlEntry.SetText("")
		w.status.clear()
		w.refresh()
	})
}

func (w *mainWindow) setInputEnabled(enabled bool) {
	w.urlEntry.SetSensitive(enabled)
	w.addButton.SetSensitive(enabled)
}

func (w *mainWindow) refreshLoop(ctx context.Context) {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.refresh()
		}
	}
}

// refresh loads the downloads off the UI thread; overlapping refreshes are skipped.
func (w *mainWindow) refresh() {
	if !w.refreshing.CompareAndSwap(false, true) {
		return
	}

	go func() {
		downloads, err := w.h.getDownloads()

		onUI(func() {
			defer w.refreshing.Store(false)
			w.applyDownloads(downloads, err)
		})
	}()
}

func (w *mainWindow) applyDownloads(downloads []DownloadInfo, err error) {
	if err != nil {
		// Report once, not on every tick while it keeps failing.
		if !w.loadFailed {
			w.status.failed("Failed to load downloads", err)
			w.loadFailed = true
		}
		return
	}

	if w.loadFailed {
		w.status.clear()
		w.loadFailed = false
	}

	w.updateProfileButton()

	seen := make(map[int64]bool, len(downloads))

	for _, download := range downloads {
		seen[download.Info.ID] = true

		if row, exists := w.rows[download.Info.ID]; exists {
			row.update(download)
			continue
		}

		row := newDownloadRow(w, download)
		w.rows[download.Info.ID] = row
		w.list.Append(row.row)
	}

	for id, row := range w.rows {
		if !seen[id] {
			row.dispose()
			w.list.Remove(row.row)
			delete(w.rows, id)
		}
	}
}

// ---------- Background listeners ----------

func (w *mainWindow) listen(ctx context.Context, events <-chan downloadmanager.DownloadEvent, conflicts <-chan downloadmanager.FileConflictRequest) {
	go func() {
		for event := range events {
			event := event
			onUI(func() { showDownloadNotification(w.app, event) })
		}
	}()

	go func() {
		<-ctx.Done()
		onUI(w.app.Quit)
	}()

	go func() {
		for request := range conflicts {
			request := request

			onUI(func() {
				showFileConflictNotification(w.app, request.FileName)
				w.window.Present()
				showFileConflictDialog(w.window, request)
			})
		}
	}()
}
