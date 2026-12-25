package instance

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/omarSemgey/The-Loader/internal/paths"
)

var ErrAlreadyRunning = errors.New("another instance is already running")

func Acquire() (*os.File, error) {
	runtimeDirectory := paths.RuntimeDir()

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
			return nil, ErrAlreadyRunning
		}

		return nil, fmt.Errorf("acquire instance lock: %w", err)
	}

	return file, nil
}

func socketPath() (string, error) {
	runtimeDirectory := paths.RuntimeDir()

	if runtimeDirectory == "" {
		return "", fmt.Errorf("XDG_RUNTIME_DIR is not set")
	}

	return filepath.Join(runtimeDirectory, "the-loader-instance.sock"), nil
}

func NotifyExisting(request string) error {
	path, err := socketPath()
	if err != nil {
		return err
	}

	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("unix", path, 200*time.Millisecond)

		if err == nil {
			writeErr := json.NewEncoder(conn).Encode(request)
			closeErr := conn.Close()

			if writeErr != nil {
				return fmt.Errorf("send request to running instance: %w", writeErr)
			}

			return closeErr
		}

		time.Sleep(50 * time.Millisecond)
	}

	return fmt.Errorf("could not contact the running The-Loader instance")
}

func StartServer(
	showRequests chan<- struct{},
	addMagnet func(string) error,
) (net.Listener, error) {
	path, err := socketPath()
	if err != nil {
		return nil, err
	}

	_ = os.Remove(path)

	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen on instance socket: %w", err)
	}

	if err := os.Chmod(path, 0600); err != nil {
		listener.Close()
		return nil, err
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			go func(conn net.Conn) {
				defer conn.Close()

				var request string
				if err := json.NewDecoder(conn).Decode(&request); err != nil {
					slog.Warn("Could not read request from another instance.", "error", err)
					return
				}

				if err := HandleRequest(request, showRequests, addMagnet); err != nil {
					slog.Error("Could not handle request from another instance.", "error", err)
				}
			}(conn)
		}
	}()

	return listener, nil
}

func HandleRequest(
	request string,
	showRequests chan<- struct{},
	addMagnet func(string) error,
) error {
	request = strings.TrimSpace(request)

	if strings.HasPrefix(strings.ToLower(request), "magnet:") {
		if addMagnet == nil {
			return fmt.Errorf("magnet handler is not configured")
		}

		return addMagnet(request)
	}

	select {
	case showRequests <- struct{}{}:
	default:
		// A show request is already queued.
	}

	return nil
}
