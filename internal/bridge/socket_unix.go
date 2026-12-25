//go:build !windows

package bridge

import "os"

func restrictSocket(path string) error { return os.Chmod(path, 0600) }
