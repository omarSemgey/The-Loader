
package instance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAcquire(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	file, err := Acquire()
	if err != nil {
		t.Fatalf("Acquire failed: %v", err)
	}
	defer file.Close()

	info, err := os.Stat(filepath.Join(runtimeDir, "the-loader.lock"))
	if err != nil {
		t.Fatalf("lock file was not created: %v", err)
	}

	if info.Mode().Perm() != 0600 {
		t.Errorf("expected permissions 0600, got %04o", info.Mode().Perm())
	}
}

func TestAcquireAlreadyLocked(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	first, err := Acquire()
	if err != nil {
		t.Fatalf("first Acquire failed: %v", err)
	}
	defer first.Close()

	_, err = Acquire()
	if err == nil {
		t.Fatal("expected second Acquire to fail")
	}

	if !strings.Contains(err.Error(), "already running") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestAcquireXDGRuntimeDirNotSet(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")

	_, err := Acquire()
	if err == nil {
		t.Fatal("expected error when XDG_RUNTIME_DIR is not set")
	}
}
