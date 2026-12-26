package httpengine

import (
	"regexp"
	"runtime"
	"strings"
)

var windowsForbidden = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

var windowsReserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\.|$)`)

func safeFileName(name string) string {
	if runtime.GOOS != "windows" {
		return name
	}

	name = strings.TrimRight(windowsForbidden.ReplaceAllString(name, "_"), ". ")

	if name == "" {
		return "download"
	}

	if windowsReserved.MatchString(name) {
		return "_" + name
	}

	return name
}
