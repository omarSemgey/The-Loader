package gui

import (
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
	wide  bool // wider entry, for long values such as paths
}

type settingsGroup struct {
	title    string
	settings []settingSpec
}

// newSettingsPage builds the page from the current config. It is rebuilt each time it is opened.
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
	ms := func(d time.Duration) string { return strconv.FormatInt(d.Milliseconds(), 10) }
	i64 := func(n int64) string { return strconv.FormatInt(n, 10) }

	return []settingsGroup{
		{"General", []settingSpec{
			{"download_directory", "Download directory", "Directory where downloaded files are stored.", c.DownloadDirectory, true},
		}},
		{"Connections", []settingSpec{
			{"max_connections", "Maximum connections", "Maximum number of connections used for a single download.", strconv.Itoa(c.MaxConnections), false},
			{"max_concurrent_downloads", "Maximum concurrent downloads", "Maximum number of downloads running at the same time.", strconv.Itoa(c.MaxConcurrentDownloads), false},
			{"response_header_timeout", "Response header timeout", "Maximum time to wait for response headers, in seconds.", strconv.FormatInt(int64(c.ResponseHeaderTimeout.Seconds()), 10), false},
			{"limiter_burst", "Limiter burst", "Token bucket burst capacity, in bytes.", strconv.Itoa(c.LimiterBurst), false},
		}},
		{"Chunking", []settingSpec{
			{"initial_chunk_size", "Initial chunk size", "Initial download chunk size, in bytes.", i64(c.InitialChunkSize), false},
			{"min_chunk_size", "Minimum chunk size", "Minimum allowed chunk size, in bytes.", i64(c.MinChunkSize), false},
			{"max_chunk_size", "Maximum chunk size", "Maximum allowed chunk size, in bytes.", i64(c.MaxChunkSize), false},
			{"progress_checkpoint_size", "Progress checkpoint size", "How many bytes are downloaded before progress is saved to disk. Used for ranged downloads.", i64(c.ProgressCheckpointSize), false},
			{"high_latency_threshold", "High latency threshold", "Latency above which chunk size adjustment treats the connection as slow, in milliseconds.", ms(c.HighLatencyThreshold), false},
			{"low_latency_threshold", "Low latency threshold", "Latency below which chunk size adjustment treats the connection as fast, in milliseconds.", ms(c.LowLatencyThreshold), false},
		}},
		{"Metadata retries", []settingSpec{
			{"metadata_max_attempts", "Maximum attempts", "Maximum number of attempts to retrieve download metadata.", strconv.Itoa(c.MetadataMaxAttempts), false},
			{"metadata_retry_base_delay", "Base retry delay", "Initial delay between metadata retries, in milliseconds.", ms(c.MetadataRetryBaseDelay), false},
			{"metadata_retry_max_delay", "Maximum retry delay", "Maximum delay between metadata retries, in milliseconds.", ms(c.MetadataRetryMaxDelay), false},
		}},
		{"Chunk retries", []settingSpec{
			{"chunk_max_attempts", "Maximum attempts", "Maximum number of attempts to download a chunk.", strconv.Itoa(c.ChunkMaxAttempts), false},
			{"chunk_retry_base_delay", "Base retry delay", "Initial delay between chunk retries, in milliseconds.", ms(c.ChunkRetryBaseDelay), false},
			{"chunk_retry_max_delay", "Maximum retry delay", "Maximum delay between chunk retries, in milliseconds.", ms(c.ChunkRetryMaxDelay), false},
		}},
		{"Monitoring", []settingSpec{
			{"monitor_interval", "Monitor interval", "How often download speeds and statistics are updated, in milliseconds.", ms(c.MonitorInterval), false},
			{"speed_smoothing_alpha", "Speed smoothing alpha", "Speed smoothing factor between 0 and 1.", strconv.FormatFloat(c.SpeedSmoothingAlpha, 'f', -1, 64), false},
		}},
	}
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

		apply.SetSensitive(false)
		status.info("Saving " + spec.title + "...")

		runAsync(func() error { return h.updateConfigValue(spec.key, value) }, func(err error) {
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
	speedEntry.SetPlaceholderText("Maximum speed in KB/second (0 = unlimited)")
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

		runAsync(func() error { return h.deleteSpeedProfile(id) }, func(err error) {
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

		maxSpeedKB, err := strconv.ParseInt(speedText, 10, 64)
		if err != nil || maxSpeedKB < 0 {
			status.show("Enter a valid speed in KB/s (0 for unlimited).", true)
			return
		}

		createButton.SetSensitive(false)
		status.info("Creating speed profile...")

		runAsync(func() error { return h.createSpeedProfile(name, maxSpeedKB*1024) }, func(err error) {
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
	deleteButton.ConnectClicked(func() { onDelete(profile.ID, deleteButton) })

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
