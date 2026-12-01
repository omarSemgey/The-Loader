package downloadmanager

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenWithXDG(t *testing.T) {
	binDir := t.TempDir()
	outputFile := filepath.Join(t.TempDir(), "opened-path")

	script := `#!/bin/sh
printf '%s' "$1" > "$XDG_OPEN_OUTPUT"
`

	scriptPath := filepath.Join(binDir, "xdg-open")
	if err := os.WriteFile(scriptPath, []byte(script), 0700); err != nil {
		t.Fatalf("failed to create fake xdg-open: %v", err)
	}

	t.Setenv("PATH", binDir)
	t.Setenv("XDG_OPEN_OUTPUT", outputFile)

	expectedPath := "/tmp/example file.zip"

	if err := openWithXDG(expectedPath); err != nil {
		t.Fatalf("openWithXDG failed: %v", err)
	}

	// openWithXDG starts the process asynchronously.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(outputFile)
		if err == nil {
			if string(data) != expectedPath {
				t.Fatalf("expected path %q, got %q", expectedPath, string(data))
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("xdg-open was not executed")
}

func TestOpenWithXDGCommandNotFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	err := openWithXDG("/tmp/example.zip")
	if err == nil {
		t.Fatal("expected an error when xdg-open is missing")
	}
}
