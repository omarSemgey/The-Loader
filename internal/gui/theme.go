package gui

import (
	_ "embed"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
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

	// GTK_THEME would override the theme set below
	os.Unsetenv("GTK_THEME")

	settings := gtk.SettingsGetForDisplay(display)
	settings.SetObjectProperty("gtk-theme-name", "Empty")

	addStylesheet(display, fallbackCSS, gtk.STYLE_PROVIDER_PRIORITY_FALLBACK)
	watchThemeColors(display)
	addStylesheet(display, appCSS, gtk.STYLE_PROVIDER_PRIORITY_USER+2)
}

func addStylesheet(display *gdk.Display, css string, priority uint) {
	provider := gtk.NewCSSProvider()
	provider.LoadFromString(css)
	gtk.StyleContextAddProviderForDisplay(display, provider, priority)
}

// themeColorsPath returns where the user's color file is read from:
//
//	Linux: $XDG_DATA_HOME/the-loader/the-loader.css (default ~/.local/share/...)
//	Windows: %LOCALAPPDATA%\the-loader\the-loader.css
//	macOS: ~/Library/Application Support/the-loader/the-loader.css
func themeColorsPath() (string, error) {
	if runtime.GOOS == "darwin" {
		dir, err := os.UserConfigDir() // ~/Library/Application Support on macOS
		if err != nil {
			return "", err
		}

		return filepath.Join(dir, "the-loader", "the-loader.css"), nil
	}

	dataDir := os.Getenv("XDG_DATA_HOME")

	// The XDG spec says relative paths must be ignored
	if !filepath.IsAbs(dataDir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		dataDir = filepath.Join(home, ".local", "share")
	}

	if runtime.GOOS == "windows" {
		local, err := os.UserCacheDir() // %LOCALAPPDATA%
		if err != nil {
			return "", err
		}
		dataDir = local
	}

	return filepath.Join(dataDir, "the-loader", "the-loader.css"), nil
}

func watchThemeColors(display *gdk.Display) {
	colorsPath, err := themeColorsPath()
	if err != nil {
		slog.Error("Could not find theme directory", "err", err)
		return
	}

	themeDir := filepath.Dir(colorsPath)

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

	if err := os.MkdirAll(themeDir, 0o755); err != nil {
		slog.Error("Could not create theme directory", "err", err)
		return
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		slog.Error("Could not create theme file watcher", "err", err)
		return
	}

	if err := watcher.Add(themeDir); err != nil {
		slog.Error("Could not watch theme directory", "err", err)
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

				slog.Error("Theme file watcher error", "err", err)
			}
		}
	}()
}
