package instance

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

var ErrAlreadyRunning = errors.New("another instance is already running")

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
			return nil, ErrAlreadyRunning
		}

		return nil, fmt.Errorf("acquire instance lock: %w", err)
	}

	return file, nil
}

func socketPath() (string, error) {
	runtimeDirectory := os.Getenv("XDG_RUNTIME_DIR")
	
	if runtimeDirectory == "" {
		return "", fmt.Errorf("XDG_RUNTIME_DIR is not set")
	}

	return filepath.Join(runtimeDirectory, "the-loader-instance.sock"), nil
}

func NotifyExisting() error {
	path, err := socketPath()

	if err != nil {
		return err
	}

	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("unix", path, 200*time.Millisecond)
		
		if err == nil {
			_, writeErr := conn.Write([]byte("show"))
			conn.Close()
			return writeErr
		}

		time.Sleep(50 * time.Millisecond)
	}

	return fmt.Errorf("could not contact the running The-Loader instance")
}

func StartServer(showRequests chan<- struct{}) (net.Listener, error) {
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

			go func() {
				defer conn.Close()

				request := make([]byte, 4)
				
				if _, err := io.ReadFull(conn, request); err != nil {
					return
				}

				if string(request) == "show" {
					select {
					case showRequests <- struct{}{}:
					default:
						// A show request is already queued.
					}
				}
			}()
		}
	}()

	return listener, nil
}