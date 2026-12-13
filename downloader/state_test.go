package downloader

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/omarSemgey/The-Loader/database"
)

func newTestDownloader(t *testing.T) *Downloader {
	t.Helper()

	sqlDB, err := database.InitDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}

	db := database.NewDB(sqlDB)

	t.Cleanup(func() {
		sqlDB.Close()
	})

	return &Downloader{
		db:              db,
		activeDownloads: make(map[int64]activeDownload),
	}
}

func createTestDownload(t *testing.T, d *Downloader, filePath string) int64 {
	t.Helper()

	id, err := d.db.CreateDownload(database.Download{
		URL:            "https://example.com/file.zip",
		FilePath:       filePath,
		FileSize:       100,
		RangeSupported: true,
	})

	if err != nil {
		t.Fatalf("CreateDownload failed: %v", err)
	}

	return id
}

func TestFileExists(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "file.txt")

	if err := os.WriteFile(filePath, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		path string
		want bool
	}{
		{"existing file", filePath, true},
		{"missing file", filepath.Join(t.TempDir(), "missing.txt"), false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := fileExists(test.path)

			if err != nil {
				t.Fatalf("fileExists failed: %v", err)
			}

			if got != test.want {
				t.Errorf("expected %v, got %v", test.want, got)
			}
		})
	}
}

func TestValidateDownload(t *testing.T) {
	d := newTestDownloader(t)

	filePath := filepath.Join(t.TempDir(), "file.zip")

	if err := os.WriteFile(filePath, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}

	validID := createTestDownload(t, d, filePath)
	sequentialID := createTestDownload(t, d, filepath.Join(t.TempDir(), "sequential.zip"))
	emptyPathID := createTestDownload(t, d, "")
	missingFileID := createTestDownload(t, d, filepath.Join(t.TempDir(), "missing.zip"))

	tests := []struct {
		name       string
		downloadID int64
		wantErr    bool
	}{
		{"valid download", validID, false},
		{"sequential download", sequentialID, true},
		{"empty file path", emptyPathID, true},
		{"missing file", missingFileID, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := d.validateDownload(test.downloadID, true)

			if (err != nil) != test.wantErr {
				t.Errorf("expected error: %v, got: %v", test.wantErr, err)
			}
		})
	}
}

func TestPauseDownload(t *testing.T) {
	d := newTestDownloader(t)
	id := createTestDownload(t, d, filepath.Join(t.TempDir(), "file.zip"))

	ctx := startFakeWorker(t, d, id)

	if err := d.PauseDownload(id); err != nil {
		t.Fatalf("PauseDownload failed: %v", err)
	}

	if ctx.Err() != context.Canceled {
		t.Error("expected active download context to be canceled")
	}
}

func TestPauseDownloadNotActive(t *testing.T) {
	d := newTestDownloader(t)

	id := createTestDownload(t, d, filepath.Join(t.TempDir(), "file.zip"))

	if err := d.PauseDownload(id); err != nil {
		t.Fatalf("PauseDownload failed: %v", err)
	}
}

func TestToggleDownloadActive(t *testing.T) {
	d := newTestDownloader(t)

	id := createTestDownload(t, d, filepath.Join(t.TempDir(), "file.zip"))

	ctx := startFakeWorker(t, d, id)

	if err := d.ToggleDownload(id); err != nil {
		t.Fatalf("ToggleDownload failed: %v", err)
	}

	if ctx.Err() != context.Canceled {
		t.Error("expected ToggleDownload to cancel the active download")
	}
}

func startFakeWorker(t *testing.T, d *Downloader, id int64) context.Context {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		<-ctx.Done()
		close(done)
	}()

	d.activeDownloads[id] = activeDownload{
		ctx:    ctx,
		cancel: cancel,
		done:   done,
	}

	t.Cleanup(cancel)

	return ctx
}

func TestNeverStarted(t *testing.T) {
	d := newTestDownloader(t)

	existing := filepath.Join(t.TempDir(), "existing.zip")
	if err := os.WriteFile(existing, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}

	freshID := createTestDownload(t, d, filepath.Join(t.TempDir(), "fresh.zip"))
	withFileID := createTestDownload(t, d, existing)
	withPartsID := createTestDownload(t, d, filepath.Join(t.TempDir(), "parts.zip"))

	err := d.db.CreateDownloadParts(withPartsID, []database.DownloadPart{
		{StartOffset: 0, EndOffset: 99},
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		id   int64
		want bool
	}{
		{"no file and no parts", freshID, true},
		{"file on disk", withFileID, false},
		{"parts without file", withPartsID, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := d.neverStarted(test.id)
			if err != nil || got != test.want {
				t.Errorf("expected %v, got %v (error: %v)", test.want, got, err)
			}
		})
	}
}

func TestScheduleDownloadIgnoresDuplicate(t *testing.T) {
	d := newTestDownloader(t)
	id := createTestDownload(t, d, filepath.Join(t.TempDir(), "file.zip"))
	startFakeWorker(t, d, id)
	original := d.activeDownloads[id].done

	d.scheduleDownload(id, false)

	if d.activeDownloads[id].done != original {
		t.Error("expected the running download to be left alone")
	}
}
