
package gui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/omarSemgey/The-Loader/configmanager"
)

// settingSpec describes one editable config value.
type settingSpec struct {
	key   string
	title string
	desc  string
	value string
	wide  bool

	unit  string
	scale float64
}

type settingsGroup struct {
	title    string
	settings []settingSpec
}

const (
	unitNone    = ""
	unitSeconds = "seconds"
	unitKiB     = "KiB"

	secondsToMilliseconds = 1000.0
	kibibytesToBytes      = 1024.0
)

// newSettingsPage builds the page from the current config.
// It is rebuilt each time it is opened.
func newSettingsPage(h *handlers, status *statusBar) *gtk.Box {
	config := h.getConfig()

	page := gtk.NewBox(gtk.OrientationVertical, 20)
	page.Append(newSpeedProfilesSection(h, status, config.SpeedProfiles))

	for _, group := range settingsGroups(config) {
		section := newSection(group.title)
		card := newGroup()

		for _, spec := range group.settings {
			card.Append(newSettingRow(spec, h, status))
		}

		section.Append(card)
		page.Append(section)
	}

	page.Append(newRestartRow())

	return page
}

func settingsGroups(c configmanager.Config) []settingsGroup {
	seconds := func(d time.Duration) string {
		return strconv.FormatFloat(d.Seconds(), 'f', -1, 64)
	}

	kib := func(n int64) string {
		return strconv.FormatFloat(float64(n)/kibibytesToBytes, 'f', -1, 64)
	}

	return []settingsGroup{
		{
			title: "General",
			settings: []settingSpec{
				{
					key:   "download_directory",
					title: "Download directory",
					desc:  "Directory where downloaded files are stored.",
					value: c.DownloadDirectory,
					wide:  true,
				},
			},
		},
		{
			title: "Connections",
			settings: []settingSpec{
				{
					key:   "max_connections",
					title: "Maximum connections",
					desc:  "Maximum number of connections used for a single download.",
					value: strconv.Itoa(c.MaxConnections),
				},
				{
					key:   "max_concurrent_downloads",
					title: "Maximum concurrent downloads",
					desc:  "Maximum number of downloads running at the same time.",
					value: strconv.Itoa(c.MaxConcurrentDownloads),
				},
				{
					key:   "response_header_timeout",
					title: "Response header timeout",
					desc:  "Maximum time to wait for response headers, in seconds.",
					value: seconds(c.ResponseHeaderTimeout),
				},
				{
					key:   "limiter_burst",
					title: "Limiter burst",
					desc:  "Token bucket burst capacity, in KiB.",
					value: strconv.FormatFloat(float64(c.LimiterBurst)/kibibytesToBytes, 'f', -1, 64),
					unit:  unitKiB,
					scale: kibibytesToBytes,
				},
			},
		},
		{
			title: "Chunking",
			settings: []settingSpec{
				{
					key:   "initial_chunk_size",
					title: "Initial chunk size",
					desc:  "Initial download chunk size, in KiB.",
					value: kib(c.InitialChunkSize),
					unit:  unitKiB,
					scale: kibibytesToBytes,
				},
				{
					key:   "min_chunk_size",
					title: "Minimum chunk size",
					desc:  "Minimum allowed chunk size, in KiB.",
					value: kib(c.MinChunkSize),
					unit:  unitKiB,
					scale: kibibytesToBytes,
				},
				{
					key:   "max_chunk_size",
					title: "Maximum chunk size",
					desc:  "Maximum allowed chunk size, in KiB.",
					value: kib(c.MaxChunkSize),
					unit:  unitKiB,
					scale: kibibytesToBytes,
				},
				{
					key:   "progress_checkpoint_size",
					title: "Progress checkpoint size",
					desc:  "How many KiB are downloaded before progress is saved to disk. Used for ranged downloads.",
					value: kib(c.ProgressCheckpointSize),
					unit:  unitKiB,
					scale: kibibytesToBytes,
				},
				{
					key:   "high_latency_threshold",
					title: "High latency threshold",
					desc:  "Latency above which chunk size adjustment treats the connection as slow, in seconds.",
					value: seconds(c.HighLatencyThreshold),
					unit:  unitSeconds,
					scale: secondsToMilliseconds,
				},
				{
					key:   "low_latency_threshold",
					title: "Low latency threshold",
					desc:  "Latency below which chunk size adjustment treats the connection as fast, in seconds.",
					value: seconds(c.LowLatencyThreshold),
					unit:  unitSeconds,
					scale: secondsToMilliseconds,
				},
			},
		},
		{
			title: "Metadata retries",
			settings: []settingSpec{
				{
					key:   "metadata_max_attempts",
					title: "Maximum attempts",
					desc:  "Maximum number of attempts to retrieve download metadata.",
					value: strconv.Itoa(c.MetadataMaxAttempts),
				},
				{
					key:   "metadata_retry_base_delay",
					title: "Base retry delay",
					desc:  "Initial delay between metadata retries, in seconds.",
					value: seconds(c.MetadataRetryBaseDelay),
					unit:  unitSeconds,
					scale: secondsToMilliseconds,
				},
				{
					key:   "metadata_retry_max_delay",
					title: "Maximum retry delay",
					desc:  "Maximum delay between metadata retries, in seconds.",
					value: seconds(c.MetadataRetryMaxDelay),
					unit:  unitSeconds,
					scale: secondsToMilliseconds,
				},
			},
		},
		{
			title: "Chunk retries",
			settings: []settingSpec{
				{
					key:   "chunk_max_attempts",
					title: "Maximum attempts",
					desc:  "Maximum number of attempts to download a chunk.",
					value: strconv.Itoa(c.ChunkMaxAttempts),
				},
				{
					key:   "chunk_retry_base_delay",
					title: "Base retry delay",
					desc:  "Initial delay between chunk retries, in seconds.",
					value: seconds(c.ChunkRetryBaseDelay),
					unit:  unitSeconds,
					scale: secondsToMilliseconds,
				},
				{
					key:   "chunk_retry_max_delay",
					title: "Maximum retry delay",
					desc:  "Maximum delay between chunk retries, in seconds.",
					value: seconds(c.ChunkRetryMaxDelay),
					unit:  unitSeconds,
					scale: secondsToMilliseconds,
				},
			},
		},
		{
			title: "Monitoring",
			settings: []settingSpec{
				{
					key:   "monitor_interval",
					title: "Monitor interval",
					desc:  "How often download speeds and statistics are updated, in seconds.",
					value: seconds(c.MonitorInterval),
					unit:  unitSeconds,
					scale: secondsToMilliseconds,
				},
				{
					key:   "speed_smoothing_alpha",
					title: "Speed smoothing alpha",
					desc:  "Speed smoothing factor between 0 and 1.",
					value: strconv.FormatFloat(c.SpeedSmoothingAlpha, 'f', -1, 64),
				},
			},
		},
	}
}

// convertSettingValue converts a user-facing value into the unit expected
// by the config manager.
func convertSettingValue(spec settingSpec, value string) (string, error) {
	if spec.scale == 0 || spec.scale == 1 {
		return value, nil
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return "", fmt.Errorf("enter a valid number in %s", spec.unit)
	}

	if math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return "", fmt.Errorf("enter a finite number in %s", spec.unit)
	}

	converted := parsed * spec.scale

	if math.IsInf(converted, 0) ||
		converted >= float64(math.MaxInt64) ||
		converted <= float64(math.MinInt64) {
		return "", fmt.Errorf("value is too large")
	}

	return strconv.FormatInt(int64(math.Round(converted)), 10), nil
}

func newSection(title string) *gtk.Box {
	heading := gtk.NewLabel(title)
	heading.SetXAlign(0)
	heading.AddCSSClass("group-title")

	section := gtk.NewBox(gtk.OrientationVertical, 8)
	section.Append(heading)

	return section
}

// newGroup is a rounded card whose settings-row children are separated by thin dividers.
func newGroup() *gtk.Box {
	group := gtk.NewBox(gtk.OrientationVertical, 0)
	group.AddCSSClass("settings-group")

	return group
}

func newSettingRow(spec settingSpec, h *handlers, status *statusBar) *gtk.Box {
	title := gtk.NewLabel(spec.title)
	title.SetXAlign(0)
	title.AddCSSClass("setting-name")

	desc := gtk.NewLabel(spec.desc)
	desc.SetXAlign(0)
	desc.SetWrap(true)
	desc.AddCSSClass("setting-desc")

	text := gtk.NewBox(gtk.OrientationVertical, 2)
	text.SetHExpand(true)
	text.SetVAlign(gtk.AlignCenter)
	text.Append(title)
	text.Append(desc)

	width := 150
	if spec.wide {
		width = 300
	}

	input := gtk.NewEntry()
	input.SetText(spec.value)
	input.SetSizeRequest(width, -1)
	input.SetVAlign(gtk.AlignCenter)
	input.AddCSSClass("field")

	apply := gtk.NewButtonWithLabel("Apply")
	apply.SetVAlign(gtk.AlignCenter)
	apply.AddCSSClass("tonal-action")

	save := func() {
		value := strings.TrimSpace(input.Text())

		if value == "" {
			status.show(spec.title+" cannot be empty", true)
			return
		}

		backendValue, err := convertSettingValue(spec, value)
		if err != nil {
			status.show(spec.title+": "+err.Error(), true)
			return
		}

		apply.SetSensitive(false)
		status.info("Saving " + spec.title + "...")

		runAsync(func() error {
			return h.updateConfigValue(spec.key, backendValue)
		}, func(err error) {
			apply.SetSensitive(true)

			if err != nil {
				status.failed("Could not save "+spec.title, err)
				return
			}

			status.info(spec.title + " saved. Restart The Loader for the change to take effect.")
		})
	}

	apply.ConnectClicked(save)
	input.ConnectActivate(save)

	row := gtk.NewBox(gtk.OrientationHorizontal, 12)
	row.AddCSSClass("settings-row")
	row.Append(text)
	row.Append(input)
	row.Append(apply)

	return row
}

func newSpeedProfilesSection(h *handlers, status *statusBar, profiles []configmanager.SpeedProfile) *gtk.Box {
	section := newSection("Speed profiles")

	nameEntry := gtk.NewEntry()
	nameEntry.SetPlaceholderText("Profile name")
	nameEntry.AddCSSClass("field")

	speedEntry := gtk.NewEntry()
	speedEntry.SetPlaceholderText("Maximum speed in KiB/s (0 = unlimited)")
	speedEntry.AddCSSClass("field")

	createButton := gtk.NewButtonWithLabel("Create profile")
	createButton.SetHAlign(gtk.AlignStart)
	createButton.AddCSSClass("primary-action")

	inputRow := gtk.NewBox(gtk.OrientationHorizontal, 12)
	inputRow.Append(nameEntry)
	inputRow.Append(speedEntry)

	nameEntry.SetHExpand(true)
	speedEntry.SetHExpand(true)

	form := gtk.NewBox(gtk.OrientationVertical, 18)
	form.AddCSSClass("settings-row")
	form.Append(inputRow)
	form.Append(createButton)

	formCard := newGroup()
	formCard.Append(form)

	list := newGroup()
	list.AddCSSClass("profile-list")

	var rows []*gtk.Box
	var refresh func([]configmanager.SpeedProfile)

	deleteProfile := func(id int64, button *gtk.Button) {
		button.SetSensitive(false)
		status.info("Deleting speed profile...")

		runAsync(func() error {
			return h.deleteSpeedProfile(id)
		}, func(err error) {
			button.SetSensitive(true)

			if err != nil {
				status.failed("Could not delete speed profile", err)
				return
			}

			refresh(h.getConfig().SpeedProfiles)
			status.info("Speed profile deleted")
		})
	}

	refresh = func(profiles []configmanager.SpeedProfile) {
		for _, row := range rows {
			list.Remove(row)
		}
		rows = nil

		for _, profile := range profiles {
			row := newProfileRow(profile, deleteProfile)
			list.Append(row)
			rows = append(rows, row)
		}

		list.SetVisible(len(rows) > 0)
	}

	createButton.ConnectClicked(func() {
		name := strings.TrimSpace(nameEntry.Text())
		speedText := strings.TrimSpace(speedEntry.Text())

		if name == "" {
			status.show("Profile name cannot be empty", true)
			return
		}

		if speedText == "" {
			status.show("Maximum speed cannot be empty", true)
			return
		}

		maxSpeedKiB, err := strconv.ParseInt(speedText, 10, 64)
		if err != nil || maxSpeedKiB < 0 || maxSpeedKiB > math.MaxInt64/1024 {
			status.show("Enter a valid speed in KiB/s (0 for unlimited).", true)
			return
		}

		maxSpeedBytes := maxSpeedKiB * 1024

		createButton.SetSensitive(false)
		status.info("Creating speed profile...")

		runAsync(func() error {
			return h.createSpeedProfile(name, maxSpeedBytes)
		}, func(err error) {
			createButton.SetSensitive(true)

			if err != nil {
				status.failed("Could not create speed profile", err)
				return
			}

			nameEntry.SetText("")
			speedEntry.SetText("")
			refresh(h.getConfig().SpeedProfiles)
			status.info("Speed profile created")
		})
	})

	refresh(profiles)

	section.Append(formCard)
	section.Append(list)

	return section
}

func newProfileRow(profile configmanager.SpeedProfile, onDelete func(int64, *gtk.Button)) *gtk.Box {
	name := gtk.NewLabel(profile.Name)
	name.SetXAlign(0)
	name.AddCSSClass("setting-name")

	if profile.Selected {
		name.SetText(profile.Name + "  ✓")
	}

	speed := gtk.NewLabel(formatMaxDownloadSpeed(profile.MaxDownloadSpeed))
	speed.SetXAlign(0)
	speed.AddCSSClass("setting-desc")

	details := gtk.NewBox(gtk.OrientationVertical, 2)
	details.SetHExpand(true)
	details.SetVAlign(gtk.AlignCenter)
	details.Append(name)
	details.Append(speed)

	deleteButton := gtk.NewButtonWithLabel("Delete")
	deleteButton.SetVAlign(gtk.AlignCenter)
	deleteButton.AddCSSClass("danger-action")
	deleteButton.ConnectClicked(func() {
		onDelete(profile.ID, deleteButton)
	})

	row := gtk.NewBox(gtk.OrientationHorizontal, 12)
	row.AddCSSClass("settings-row")
	row.Append(details)
	row.Append(deleteButton)

	return row
}

func newRestartRow() *gtk.Box {
	notice := gtk.NewLabel("Restart the app to apply configuration changes.")
	notice.SetXAlign(0)
	notice.SetHExpand(true)
	notice.AddCSSClass("dim-label")

	restartButton := gtk.NewButtonWithLabel("Restart")
	restartButton.AddCSSClass("primary-action")
	restartButton.ConnectClicked(restartApplication)

	row := gtk.NewBox(gtk.OrientationHorizontal, 12)
	row.AddCSSClass("settings-row")
	row.Append(notice)
	row.Append(restartButton)

	card := newGroup()
	card.Append(row)

	return card
}