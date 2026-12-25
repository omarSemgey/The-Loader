package paths

import (
    "os"
    "path/filepath"
    "runtime"
)

func RuntimeDir() string {
    if runtime.GOOS == "darwin" {
        return os.TempDir()
    }
    if runtime.GOOS == "windows" {
        base, err := os.UserCacheDir()
        if err != nil {
            return ""
        }
        dir := filepath.Join(base, "the-loader", "run")
        if err := os.MkdirAll(dir, 0700); err != nil {
            return ""
        }
        return dir
    }
    return os.Getenv("XDG_RUNTIME_DIR")
}