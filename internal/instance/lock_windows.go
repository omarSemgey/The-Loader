package instance

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

const RestartEnv = "THE_LOADER_RESTART"

func lockFile(file *os.File) error {
	deadline := time.Now()
	if os.Getenv(RestartEnv) != "" {
		deadline = deadline.Add(30 * time.Second)
		os.Unsetenv(RestartEnv)
	}

	for {
		err := windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
		if !errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			return err
		}
		if time.Now().After(deadline) {
			return ErrAlreadyRunning
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func restrictSocket(string) error { return nil }
