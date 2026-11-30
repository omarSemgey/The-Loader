
package downloader

import "testing"

func TestSetFileConflictHandler(t *testing.T) {
	d := &Downloader{}

	called := false

	handler := func(filePath string) FileConflictResolution {
		called = true

		if filePath != "/downloads/file.zip" {
			t.Errorf("unexpected file path: %s", filePath)
		}

		return FileConflictKeepBoth
	}

	d.SetFileConflictHandler(handler)

	if d.onFileConflict == nil {
		t.Fatal("expected conflict handler to be set")
	}

	result := d.onFileConflict("/downloads/file.zip")

	if !called {
		t.Error("expected conflict handler to be called")
	}

	if result != FileConflictKeepBoth {
		t.Errorf("expected FileConflictKeepBoth, got %v", result)
	}
}

func TestFileConflictResolutionValues(t *testing.T) {
	if FileConflictOverwrite != 0 {
		t.Errorf("expected overwrite to be 0, got %d", FileConflictOverwrite)
	}

	if FileConflictKeepBoth != 1 {
		t.Errorf("expected keep both to be 1, got %d", FileConflictKeepBoth)
	}

	if FileConflictCancel != 2 {
		t.Errorf("expected cancel to be 2, got %d", FileConflictCancel)
	}
}
