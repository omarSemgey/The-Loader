package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

func Setup(programName string) (func(), error) {
	directory, err := logDirectory()

	if err != nil {
		return nil, err
	}

	err = os.MkdirAll(directory, 0o700)

	if err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}

	crashFile, err := os.OpenFile(filepath.Join(directory, programName+"-crash.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)

	if err != nil {
		return nil, fmt.Errorf("open crash log: %w", err)
	}

	defer crashFile.Close()

	err = debug.SetCrashOutput(crashFile, debug.CrashOptions{})

	if err != nil {
		return nil, fmt.Errorf("set crash output: %w", err)
	}

	logFile := &lumberjack.Logger{
		Filename:   filepath.Join(directory, programName+".log"),
		MaxSize:    10,
		MaxBackups: 5,
		MaxAge:     30,
		Compress:   true,
	}

	level := levelFromEnvironment()

	slog.SetDefault(slog.New(newReadableHandler(io.MultiWriter(logFile, os.Stderr), level)))

	slog.Info("Logging started.", "program", programName, "process id", os.Getpid(), "log file", logFile.Filename, "level", level)

	return func() { logFile.Close() }, nil
}

func logDirectory() (string, error) {
	stateHome := os.Getenv("XDG_STATE_HOME")

	if stateHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find home directory: %w", err)
		}

		stateHome = filepath.Join(home, ".local", "state")
	}

	if runtime.GOOS == "windows" {
		local, err := os.UserCacheDir() // %LOCALAPPDATA%
		if err != nil {
			return "", fmt.Errorf("find local app data: %w", err)
		}
		stateHome = local
	}

	return filepath.Join(stateHome, "the-loader"), nil
}

func levelFromEnvironment() slog.Level {
	text := os.Getenv("THE_LOADER_LOG_LEVEL")

	if text == "" {
		return slog.LevelDebug
	}

	var level slog.Level

	err := level.UnmarshalText([]byte(text))
	if err != nil {
		return slog.LevelDebug
	}

	return level
}

var urlWithQuery = regexp.MustCompile(`(https?://[^\s"?#]+)\?[^\s"]*`)

func RedactURLs(text string) string {
	return urlWithQuery.ReplaceAllString(text, "${1}?REDACTED")
}

func SafeURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "(unreadable address)"
	}

	parsed.User = nil
	parsed.RawQuery = ""
	parsed.Fragment = ""

	return parsed.String()
}

type Throttle struct {
	interval time.Duration
	mutex    sync.Mutex
	last     time.Time
}

func NewThrottle(interval time.Duration) *Throttle {
	return &Throttle{interval: interval}
}

func (throttle *Throttle) Allow() bool {
	throttle.mutex.Lock()
	defer throttle.mutex.Unlock()

	if time.Since(throttle.last) < throttle.interval {
		return false
	}

	throttle.last = time.Now()

	return true
}

type readableHandler struct {
	output  io.Writer
	level   slog.Level
	mutex   *sync.Mutex
	prefix  string
	details []detail
}

type detail struct {
	key   string
	value string
}

func newReadableHandler(output io.Writer, level slog.Level) *readableHandler {
	return &readableHandler{output: output, level: level, mutex: &sync.Mutex{}}
}

func (handler *readableHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= handler.level
}

func (handler *readableHandler) WithAttrs(attributes []slog.Attr) slog.Handler {
	derived := *handler
	derived.details = append([]detail(nil), handler.details...)

	for _, attribute := range attributes {
		flattenAttribute(handler.prefix, attribute, func(key, value string) {
			derived.details = append(derived.details, detail{key: key, value: value})
		})
	}

	return &derived
}

func (handler *readableHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return handler
	}

	derived := *handler
	derived.prefix = handler.prefix + name + " "

	return &derived
}

func (handler *readableHandler) Handle(_ context.Context, record slog.Record) error {
	var line strings.Builder
	var parts []string
	var stack string

	addDetail := func(key, value string) {
		if key == "stack" {
			stack = value
			return
		}

		parts = append(parts, key+": "+RedactURLs(value))
	}

	for _, existing := range handler.details {
		addDetail(existing.key, existing.value)
	}

	record.Attrs(func(attribute slog.Attr) bool {
		flattenAttribute(handler.prefix, attribute, addDetail)
		return true
	})

	if record.Level >= slog.LevelError && record.PC != 0 {
		frame, _ := runtime.CallersFrames([]uintptr{record.PC}).Next()
		parts = append(parts, fmt.Sprintf("logged at: %s:%d", filepath.Base(frame.File), frame.Line))
	}

	line.WriteString(record.Time.Format("2006-01-02 15:04:05"))
	line.WriteString("  ")
	line.WriteString(fmt.Sprintf("%-5s", record.Level.String()))
	line.WriteString("  ")
	line.WriteString(RedactURLs(record.Message))

	if len(parts) > 0 {
		line.WriteString("  (")
		line.WriteString(strings.Join(parts, "; "))
		line.WriteString(")")
	}

	line.WriteString("\n")

	if stack != "" {
		for _, stackLine := range strings.Split(strings.TrimSpace(stack), "\n") {
			line.WriteString("    ")
			line.WriteString(stackLine)
			line.WriteString("\n")
		}
	}

	handler.mutex.Lock()
	defer handler.mutex.Unlock()

	_, err := io.WriteString(handler.output, line.String())

	return err
}

func flattenAttribute(prefix string, attribute slog.Attr, add func(key, value string)) {
	value := attribute.Value.Resolve()

	if value.Kind() == slog.KindGroup {
		groupPrefix := prefix

		if attribute.Key != "" {
			groupPrefix = prefix + attribute.Key + " "
		}

		for _, member := range value.Group() {
			flattenAttribute(groupPrefix, member, add)
		}

		return
	}

	if attribute.Key == "" {
		return
	}

	add(prefix+attribute.Key, value.String())
}
