package instance

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func Acquire() (*os.File, error) {
	runtimeDirectory := os.Getenv("XDG_RUNTIME_DIR")

	if runtimeDirectory == "" {
		return nil, fmt.Errorf("XDG_RUNTIME_DIR is not set")
	}

	lockPath := filepath.Join(runtimeDirectory, "the-loader.lock")

	file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)

	if err != nil {
		return nil, fmt.Errorf("open instance lock: %w", err)
	}

	err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err != nil {
		file.Close()

		if err == syscall.EWOULDBLOCK || err == syscall.EAGAIN {
			return nil, fmt.Errorf("another instance of The-Loader is already running")
		}

		return nil, fmt.Errorf("acquire instance lock: %w", err)
	}

	return file, nil
}
