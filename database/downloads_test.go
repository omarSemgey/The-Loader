package database

import (
	"errors"
	"reflect"
	"testing"
)

func TestGetDownloadNotFound(t *testing.T) {
	s := newTestStore(t)

	_, err := s.GetDownload(999)

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestGetDownloads(t *testing.T) {
	s := newTestStore(t)

	firstID := createTestDownload(t, s)
	secondID := createTestDownload(t, s)

	downloads, err := s.GetDownloads()
	if err != nil {
		t.Fatalf("GetDownloads failed: %v", err)
	}

	if len(downloads) != 2 {
		t.Fatalf("expected 2 downloads, got %d", len(downloads))
	}

	if downloads[0].ID != secondID || downloads[1].ID != firstID {
		t.Errorf("downloads are not in descending ID order")
	}
}

func TestGetRunningDownloads(t *testing.T) {
	s := newTestStore(t)

	downloadingID := createTestDownload(t, s)
	queuedID := createTestDownload(t, s)
	pausedID := createTestDownload(t, s)

	if err := s.SetDownloadDownloading(downloadingID); err != nil {
		t.Fatal(err)
	}

	if err := s.SetDownloadPaused(pausedID); err != nil {
		t.Fatal(err)
	}

	downloads, err := s.GetRunningDownloads()
	if err != nil {
		t.Fatal(err)
	}

	got := map[int64]bool{}
	for _, download := range downloads {
		got[download.ID] = true
	}

	if len(got) != 2 || !got[downloadingID] || !got[queuedID] {
		t.Errorf("expected downloads %d and %d, got %+v", downloadingID, queuedID, downloads)
	}
}

func TestSetDownloadState(t *testing.T) {
	s := newTestStore(t)
	id := createTestDownload(t, s)

	tests := []struct {
		name  string
		set   func(int64) error
		state DownloadState
	}{
		{"downloading", s.SetDownloadDownloading, Downloading},
		{"paused", s.SetDownloadPaused, Paused},
		{"completed", s.SetDownloadCompleted, Completed},
		{"failed", s.SetDownloadFailed, Failed},
		{"queued", s.SetDownloadQueued, Queued},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.set(id); err != nil {
				t.Fatal(err)
			}

			download, err := s.GetDownload(id)
			if err != nil {
				t.Fatal(err)
			}

			if download.State != test.state {
				t.Errorf("expected %s, got %s", test.state, download.State)
			}
		})
	}
}

func TestSetDownloadStateNotFound(t *testing.T) {
	s := newTestStore(t)

	err := s.SetDownloadPaused(999)

	if err == nil {
		t.Fatal("expected error for nonexistent download")
	}
}

func TestSetDownloadRangeUnsupported(t *testing.T) {
	s := newTestStore(t)
	id := createTestDownload(t, s)

	if err := s.CreateDownloadParts(id, []DownloadPart{
		{StartOffset: 0, EndOffset: 999},
	}); err != nil {
		t.Fatal(err)
	}

	if err := s.SetDownloadRangeUnsupported(id); err != nil {
		t.Fatal(err)
	}

	download, err := s.GetDownload(id)
	if err != nil {
		t.Fatal(err)
	}

	if download.RangeSupported {
		t.Error("expected RangeSupported to be false")
	}

	parts, err := s.GetDownloadParts(id)
	if err != nil {
		t.Fatal(err)
	}

	if len(parts) != 0 {
		t.Errorf("expected parts to be deleted, got %d", len(parts))
	}
}

func TestUpdateDownloadURL(t *testing.T) {
	s := newTestStore(t)
	id := createTestDownload(t, s)

	newURL := "https://example.com/new.zip"

	if err := s.UpdateDownloadURL(id, newURL); err != nil {
		t.Fatal(err)
	}

	download, err := s.GetDownload(id)
	if err != nil {
		t.Fatal(err)
	}

	if download.URL != newURL {
		t.Errorf("expected URL %q, got %q", newURL, download.URL)
	}
}

func TestUpdateDownloadInfo(t *testing.T) {
	s := newTestStore(t)
	id := createTestDownload(t, s)

	info := DownloadRequestInfo{
		URL:           "https://example.com/updated.zip",
		Cookie:        "session=test",
		Authorization: "",
		Referrer:      "https://example.com",
		UserAgent:     "Test Agent",
		Headers:       map[string]string{"Accept": "application/json"},
	}

	if err := s.UpdateDownloadInfo(id, info); err != nil {
		t.Fatal(err)
	}

	download, err := s.GetDownload(id)
	if err != nil {
		t.Fatal(err)
	}

	if download.URL != info.URL ||
		download.Referrer != info.Referrer ||
		download.UserAgent != info.UserAgent ||
		!reflect.DeepEqual(download.Headers, info.Headers) ||
		!download.RequiresCredentials {
		t.Errorf("download info mismatch: %+v", download)
	}
}

func TestDeleteDownload(t *testing.T) {
	s := newTestStore(t)
	id := createTestDownload(t, s)

	if err := s.CreateDownloadParts(id, []DownloadPart{
		{StartOffset: 0, EndOffset: 999},
	}); err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteDownload(id); err != nil {
		t.Fatal(err)
	}

	_, err := s.GetDownload(id)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}

	parts, err := s.GetDownloadParts(id)
	if err != nil {
		t.Fatal(err)
	}

	if len(parts) != 0 {
		t.Errorf("expected no remaining parts, got %d", len(parts))
	}
}

func TestDeleteDownloadNotFound(t *testing.T) {
	s := newTestStore(t)

	if err := s.DeleteDownload(999); err == nil {
		t.Fatal("expected error for nonexistent download")
	}
}
