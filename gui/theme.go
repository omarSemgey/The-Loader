package gui

import (
	_ "embed"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/fsnotify/fsnotify"
)

//go:embed assets/fallback.css
var fallbackCSS string

//go:embed assets/style.css
var appCSS string

var themeOnce sync.Once

func applyTheme() {
	display := gdk.DisplayGetDefault()
	if display == nil {
		return
	}

	settings := gtk.SettingsGetForDisplay(display)

	settings.SetObjectProperty("gtk-theme-name", "Empty")

	addStylesheet(display, fallbackCSS, gtk.STYLE_PROVIDER_PRIORITY_FALLBACK)
	watchMatugenColors(display)
	addStylesheet(display, appCSS, gtk.STYLE_PROVIDER_PRIORITY_APPLICATION+1)
}

func addStylesheet(display *gdk.Display, css string, priority uint) {
	provider := gtk.NewCSSProvider()
	provider.LoadFromString(css)
	gtk.StyleContextAddProviderForDisplay(display, provider, priority)
}

func watchMatugenColors(display *gdk.Display) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		slog.Error("Could not find config directory", "err", err)
		return
	}

	gtkConfigDir := filepath.Join(configDir, "gtk-4.0")
	colorsPath := filepath.Join(gtkConfigDir, "colors.css")

	provider := gtk.NewCSSProvider()
	gtk.StyleContextAddProviderForDisplay(display, provider, gtk.STYLE_PROVIDER_PRIORITY_USER+1)

	reload := func() {
		if _, err := os.Stat(colorsPath); err != nil {
			provider.LoadFromString("")
			return
		}

		provider.LoadFromPath(colorsPath)
	}
	reload()

	if err := os.MkdirAll(gtkConfigDir, 0o755); err != nil {
		slog.Error("Could not create GTK config directory", "err", err)
		return
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		slog.Error("Could not create Matugen file watcher", "err", err)
		return
	}

	if err := watcher.Add(gtkConfigDir); err != nil {
		slog.Error("Could not watch Matugen config directory", "err", err)
		watcher.Close()
		return
	}

	go func() {
		defer watcher.Close()

		var debounce *time.Timer

		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}

				if filepath.Clean(event.Name) != colorsPath || event.Op == fsnotify.Chmod {
					continue
				}

				if debounce != nil {
					debounce.Stop()
				}

				debounce = time.AfterFunc(150*time.Millisecond, func() { onUI(reload) })

			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}

				slog.Error("Matugen file watcher error", "err", err)
			}
		}
	}()
}
