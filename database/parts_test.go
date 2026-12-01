package database

import "testing"

func TestCreateDownloadParts(t *testing.T) {
	s := newTestStore(t)
	id := createTestDownload(t, s)

	parts := []DownloadPart{
		{StartOffset: 0, EndOffset: 499, CurrentOffset: 0},
		{StartOffset: 500, EndOffset: 999, CurrentOffset: 500},
	}

	if err := s.CreateDownloadParts(id, parts); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetDownloadParts(id)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != len(parts) {
		t.Fatalf("expected %d parts, got %d", len(parts), len(got))
	}

	for i := range parts {
		if got[i].StartOffset != parts[i].StartOffset || got[i].EndOffset != parts[i].EndOffset || got[i].CurrentOffset != parts[i].CurrentOffset || got[i].DownloadID != id {
			t.Errorf("part %d mismatch: got %+v", i, got[i])
		}
	}
}

func TestCreateDownloadPartsRollback(t *testing.T) {
	s := newTestStore(t)
	id := createTestDownload(t, s)

	parts := []DownloadPart{
		{StartOffset: 0, EndOffset: 499},
		{StartOffset: 0, EndOffset: 999},
	}

	if err := s.CreateDownloadParts(id, parts); err == nil {
		t.Fatal("expected insert error")
	}

	got, err := s.GetDownloadParts(id)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 0 {
		t.Fatalf("expected 0 parts after rollback, got %d", len(got))
	}
}

func TestGetDownloadParts(t *testing.T) {
	s := newTestStore(t)

	firstID := createTestDownload(t, s)
	secondID := createTestDownload(t, s)

	if err := s.CreateDownloadParts(firstID, []DownloadPart{
		{StartOffset: 0, EndOffset: 499},
		{StartOffset: 500, EndOffset: 999},
	}); err != nil {
		t.Fatal(err)
	}

	if err := s.CreateDownloadParts(secondID, []DownloadPart{
		{StartOffset: 0, EndOffset: 999},
	}); err != nil {
		t.Fatal(err)
	}

	parts, err := s.GetDownloadParts(firstID)
	if err != nil {
		t.Fatal(err)
	}

	if len(parts) != 2 {
		t.Fatalf("expected 2 parts, got %d", len(parts))
	}

	for _, part := range parts {
		if part.DownloadID != firstID {
			t.Errorf("expected download ID %d, got %d", firstID, part.DownloadID)
		}
	}
}

func TestUpdateDownloadPart(t *testing.T) {
	s := newTestStore(t)
	id := createTestDownload(t, s)

	if err := s.CreateDownloadParts(id, []DownloadPart{
		{StartOffset: 0, EndOffset: 999, CurrentOffset: 0},
	}); err != nil {
		t.Fatal(err)
	}

	parts, err := s.GetDownloadParts(id)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.UpdateDownloadPart(parts[0].ID, 500); err != nil {
		t.Fatal(err)
	}

	updated, err := s.GetDownloadParts(id)
	if err != nil {
		t.Fatal(err)
	}

	if updated[0].CurrentOffset != 500 {
		t.Errorf("expected offset 500, got %d", updated[0].CurrentOffset)
	}
}

func TestUpdateDownloadPartNotFound(t *testing.T) {
	s := newTestStore(t)

	if err := s.UpdateDownloadPart(999, 500); err == nil {
		t.Fatal("expected error for nonexistent part")
	}
}
