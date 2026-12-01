package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func startTestServer(
	t *testing.T,
	addDownload func(DownloadRequest) (int64, error),
) (string, context.CancelFunc, <-chan struct{}, <-chan error) {
	t.Helper()

	socketPath := filepath.Join(t.TempDir(), "the-loader.sock")
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	result := make(chan error, 1)

	go func() {
		result <- Serve(ctx, socketPath, addDownload)
		close(done)
	}()

	deadline := time.Now().Add(2 * time.Second)

	for {
		if _, err := os.Stat(socketPath); err == nil {
			break
		}

		select {
		case <-done:
			t.Fatalf("server stopped before creating socket: %v", <-result)
		default:
		}

		if time.Now().After(deadline) {
			cancel()
			t.Fatal("server did not create socket in time")
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("server did not shut down")
		}
	})

	return socketPath, cancel, done, result
}

func sendTestRequest(t *testing.T, socketPath string, request DownloadRequest) Response {
	t.Helper()

	conn, err := net.DialTimeout("unix", socketPath, time.Second)
	if err != nil {
		t.Fatalf("failed to connect to server: %v", err)
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("failed to set connection deadline: %v", err)
	}

	if err := json.NewEncoder(conn).Encode(request); err != nil {
		t.Fatalf("failed to send request: %v", err)
	}

	var response Response
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		t.Fatalf("failed to read response: %v", err)
	}

	return response
}

func TestServeAcceptedDownload(t *testing.T) {
	request := DownloadRequest{
		Type: "download",
		URL:  "https://example.com/file.zip",
	}

	called := make(chan DownloadRequest, 1)

	socketPath, _, _, _ := startTestServer(t, func(req DownloadRequest) (int64, error) {
		called <- req
		return 42, nil
	})

	response := sendTestRequest(t, socketPath, request)

	if !response.Accepted {
		t.Fatalf("expected request to be accepted, got: %+v", response)
	}

	if response.DownloadID != 42 {
		t.Errorf("expected download ID 42, got %d", response.DownloadID)
	}

	select {
	case got := <-called:
		if got.URL != request.URL || got.Type != request.Type {
			t.Errorf("unexpected request passed to callback: %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("addDownload callback was not called")
	}
}

func TestServeRejectedDownload(t *testing.T) {
	socketPath, _, _, _ := startTestServer(t, func(DownloadRequest) (int64, error) {
		return 0, errors.New("download failed")
	})

	response := sendTestRequest(t, socketPath, DownloadRequest{
		Type: "download",
		URL:  "https://example.com/file.zip",
	})

	if response.Accepted {
		t.Fatal("expected request to be rejected")
	}

	if response.Error != "download failed" {
		t.Errorf("expected download failed error, got %q", response.Error)
	}
}

func TestServeUnknownRequestType(t *testing.T) {
	called := make(chan struct{}, 1)

	socketPath, _, _, _ := startTestServer(t, func(DownloadRequest) (int64, error) {
		called <- struct{}{}
		return 1, nil
	})

	response := sendTestRequest(t, socketPath, DownloadRequest{
		Type: "unsupported",
	})

	if response.Accepted {
		t.Fatal("expected unsupported request to be rejected")
	}

	if response.Error != "unknown request type" {
		t.Errorf("unexpected error: %q", response.Error)
	}

	select {
	case <-called:
		t.Error("addDownload should not be called for an unknown request type")
	default:
	}
}

func TestServeSocketPermissions(t *testing.T) {
	socketPath, _, _, _ := startTestServer(t, func(DownloadRequest) (int64, error) {
		return 1, nil
	})

	info, err := os.Stat(socketPath)
	if err != nil {
		t.Fatalf("failed to stat socket: %v", err)
	}

	if info.Mode().Perm() != 0600 {
		t.Errorf("expected socket permissions 0600, got %04o", info.Mode().Perm())
	}
}

func TestServeShutdown(t *testing.T) {
	socketPath, cancel, done, result := startTestServer(t, func(DownloadRequest) (int64, error) {
		return 1, nil
	})

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not stop after context cancellation")
	}

	if err := <-result; err != nil {
		t.Fatalf("expected clean shutdown, got: %v", err)
	}

	if _, err := os.Stat(socketPath); !os.IsNotExist(err) {
		t.Errorf("expected socket to be removed, stat error: %v", err)
	}
}
