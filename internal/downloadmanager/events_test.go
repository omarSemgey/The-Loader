package downloadmanager

import (
	"testing"

	"github.com/omarSemgey/The-Loader/internal/database"
)

func newEventTestManager(t *testing.T) *Manager {
	t.Helper()

	sqlDB, err := database.InitDB(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("failed to initialize database: %v", err)
	}

	db := database.NewDB(sqlDB)

	t.Cleanup(func() {
		sqlDB.Close()
	})

	return &Manager{
		db:     db,
		events: make(chan DownloadEvent, 128),
	}
}

func TestPublishDownloadEvent(t *testing.T) {
	m := newEventTestManager(t)

	m.publishDownloadEvent(DownloadEventAdded, 42)

	select {
	case event := <-m.Events():
		if event.Type != DownloadEventAdded {
			t.Errorf("expected event type %d, got %d", DownloadEventAdded, event.Type)
		}

		if event.DownloadID != 42 {
			t.Errorf("expected download ID 42, got %d", event.DownloadID)
		}

	default:
		t.Fatal("expected an event, got none")
	}
}

func TestHandleDownloadFinished(t *testing.T) {
	tests := []struct {
		name      string
		completed bool
		wantType  DownloadEventType
	}{
		{
			name:      "completed download",
			completed: true,
			wantType:  DownloadEventCompleted,
		},
		{
			name:      "failed download",
			completed: false,
			wantType:  DownloadEventFailed,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			m := newEventTestManager(t)

			m.handleDownloadFinished(42, test.completed)

			select {
			case event := <-m.Events():
				if event.Type != test.wantType {
					t.Errorf("expected event type %d, got %d", test.wantType, event.Type)
				}

				if event.DownloadID != 42 {
					t.Errorf("expected download ID 42, got %d", event.DownloadID)
				}

			default:
				t.Fatal("expected an event, got none")
			}
		})
	}
}

func TestPublishDownloadEventAfterShutdown(t *testing.T) {
	m := newEventTestManager(t)
	m.shuttingDown.Store(true)

	m.publishDownloadEvent(DownloadEventAdded, 42)

	select {
	case event := <-m.Events():
		t.Fatalf("unexpected event after shutdown: %+v", event)
	default:
	}
}

func TestHandleDownloadFinishedAfterShutdown(t *testing.T) {
	m := newEventTestManager(t)
	m.shuttingDown.Store(true)

	m.handleDownloadFinished(42, true)

	select {
	case event := <-m.Events():
		t.Fatalf("unexpected event after shutdown: %+v", event)
	default:
	}
}
