package paths

import (
    "os"
    "runtime"
)

func RuntimeDir() string {
    if runtime.GOOS == "darwin" {
        return os.TempDir()
    }
    return os.Getenv("XDG_RUNTIME_DIR")
}