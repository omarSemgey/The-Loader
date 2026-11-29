package downloader

import (
	"fmt"
	"runtime/debug"
)

func recoverIntoError(destination *error) {
	recovered := recover()

	if recovered != nil {
		*destination = fmt.Errorf("panic: %v\n%s", recovered, debug.Stack())
	}
}
