package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"

	"github.com/omarSemgey/The-Loader/internal/bridge"
	"github.com/omarSemgey/The-Loader/internal/logging"
	"github.com/omarSemgey/The-Loader/internal/paths"
)

const maxMessageSize = 1024 * 1024

func main() {
	closeLogging, err := logging.Setup("native-host")
	if err == nil {
		defer closeLogging()
	}

	request, err := readMessage()
	if err != nil {
		reject("read the download message from Firefox", err)
		return
	}

	socketDirectory := paths.RuntimeDir()
	if socketDirectory == "" {
		reject("find the folder of The-Loader's socket", errors.New("XDG_RUNTIME_DIR is not set"))
		return
	}

	socketPath := filepath.Join(socketDirectory, "the-loader.sock")

	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		reject("connect to The-Loader", err)
		return
	}
	defer conn.Close()

	err = json.NewEncoder(conn).Encode(request)
	if err != nil {
		reject("send the download request to The-Loader", err)
		return
	}

	var response bridge.Response

	err = json.NewDecoder(conn).Decode(&response)
	if err != nil {
		reject("read the answer from The-Loader", err)
		return
	}

	if response.Accepted {
		slog.Info("The-Loader accepted a download from the browser.", "download", response.DownloadID, "address", logging.SafeURL(request.URL))
	} else {
		slog.Warn("The-Loader refused a download from the browser.", "address", logging.SafeURL(request.URL), "reason", response.Error)
	}

	writeMessage(response)
}

func reject(step string, err error) {
	slog.Error("The browser download could not be passed on to The-Loader.", "step that failed", step, "error", err)

	writeMessage(bridge.Response{
		Accepted: false,
		Error:    fmt.Sprintf("%s: %v", step, err),
	})
}

func readMessage() (bridge.DownloadRequest, error) {
	var request bridge.DownloadRequest

	var size uint32

	err := binary.Read(os.Stdin, binary.NativeEndian, &size)
	if err != nil {
		return request, fmt.Errorf("read message size: %w", err)
	}

	if size == 0 {
		return request, errors.New("empty native message")
	}

	if size > maxMessageSize {
		return request, fmt.Errorf("native message too large: %d bytes", size)
	}

	data := make([]byte, size)

	_, err = io.ReadFull(os.Stdin, data)
	if err != nil {
		return request, fmt.Errorf("read message body: %w", err)
	}

	err = json.Unmarshal(data, &request)
	if err != nil {
		return request, fmt.Errorf("decode native message: %w", err)
	}

	return request, nil
}

func writeMessage(value any) {
	data, err := json.Marshal(value)
	if err != nil {
		slog.Error("Could not encode the answer for Firefox.", "error", err)
		return
	}

	err = binary.Write(os.Stdout, binary.NativeEndian, uint32(len(data)))
	if err != nil {
		slog.Error("Could not send the answer size to Firefox.", "error", err)
		return
	}

	_, err = os.Stdout.Write(data)
	if err != nil {
		slog.Error("Could not send the answer to Firefox.", "error", err)
	}
}
