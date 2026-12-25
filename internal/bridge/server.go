package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"runtime/debug"
	"sync"

	"github.com/omarSemgey/The-Loader/internal/logging"
)

func Serve(ctx context.Context, socketPath string, addDownload func(DownloadRequest) (int64, error)) error {
	err := os.Remove(socketPath)

	if err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("Could not remove the old browser socket file.", "socket", socketPath, "error", err)
	}

	listener, err := net.Listen("unix", socketPath)

	if err != nil {
		return fmt.Errorf("listen on browser socket: %w", err)
	}

	defer listener.Close()
	defer os.Remove(socketPath)

	err = restrictSocket(socketPath)

	if err != nil {
		return fmt.Errorf("restrict browser socket permissions: %w", err)
	}

	var (
		connectionsMu sync.Mutex
		closed        bool
		handlers      sync.WaitGroup
		conns         = make(map[net.Conn]struct{})
	)

	stop := context.AfterFunc(ctx, func() {
		connectionsMu.Lock()
		defer connectionsMu.Unlock()

		closed = true
		listener.Close()

		for conn := range conns {
			conn.Close()
		}
	})

	defer stop()
	defer listener.Close()

	slog.Info("The browser bridge is waiting for downloads from the extension.", "socket", socketPath)

	for {
		conn, err := listener.Accept()

		if err != nil {
			if ctx.Err() != nil {
				break
			}
			return fmt.Errorf("accept browser connection: %w", err)
		}

		connectionsMu.Lock()

		if closed {
			connectionsMu.Unlock()
			conn.Close()
			break
		}

		conns[conn] = struct{}{}

		handlers.Add(1)

		connectionsMu.Unlock()

		go func() {
			defer handlers.Done()
			defer conn.Close()

			handleConnection(conn, addDownload)

			connectionsMu.Lock()
			delete(conns, conn)
			connectionsMu.Unlock()
		}()
	}

	handlers.Wait()
	return nil
}

func handleConnection(conn net.Conn, addDownload func(DownloadRequest) (int64, error)) {
	defer conn.Close()

	defer func() {
		recovered := recover()

		if recovered != nil {
			slog.Error("The browser bridge crashed while handling a download (panic).", "panic", recovered, "stack", string(debug.Stack()))
		}
	}()

	var request DownloadRequest
	err := json.NewDecoder(conn).Decode(&request)
	if err != nil {
		slog.Error("The browser extension sent a message that could not be read.", "error", err)
		return
	}

	if request.Type != "download" {
		slog.Warn("The browser extension sent a request type that is not supported.", "type", request.Type)

		sendResponse(conn, Response{
			Accepted: false,
			Error:    "unknown request type",
		})

		return
	}

	id, err := addDownload(request)
	if err != nil {
		slog.Error("Could not add the download sent by the browser.", "address", logging.SafeURL(request.URL), "error", err)

		sendResponse(conn, Response{
			Accepted: false,
			Error:    err.Error(),
		})

		return
	}

	slog.Info("Accepted a download from the browser.", "download", id, "address", logging.SafeURL(request.URL))

	sendResponse(conn, Response{
		Accepted:   true,
		DownloadID: id,
	})
}

func sendResponse(conn net.Conn, response Response) {
	err := json.NewEncoder(conn).Encode(response)
	if err != nil {
		slog.Error("Could not send the answer back to the browser extension.", "error", err)
	}
}
