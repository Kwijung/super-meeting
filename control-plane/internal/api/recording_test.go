package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/iacloud/super-meeting/control-plane/internal/recording"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

// newTestRouterWithRecording constructs a test router with a custom recordingService.
func newTestRouterWithRecording(rec recordingService) http.Handler {
	iss := token.NewIssuer("k", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	return NewRouter(fakeAuth{}, &fakeRooms{}, iss, slog.New(slog.NewTextHandler(io.Discard, nil)), &fakeChat{}, rec, "devkey", "devsecret-at-least-32-chars-long-xxxxx", &fakeMeeting{})
}

// fakeRecording is a happy-path recordingService fake.
type fakeRecording struct{}

func (f *fakeRecording) Start(_ context.Context, room, sender string) (recording.RecordingDTO, error) {
	return recording.RecordingDTO{ID: "rec-1", Room: room, Status: "active", StartedBy: sender}, nil
}

func (f *fakeRecording) Stop(_ context.Context, _ string) error { return nil }

func (f *fakeRecording) List(_ context.Context, room string) ([]recording.RecordingDTO, error) {
	return []recording.RecordingDTO{
		{ID: "rec-1", Room: room, Status: "active"},
	}, nil
}

func (f *fakeRecording) PlaybackURL(_ context.Context, _ string) (string, error) {
	return "https://example.com/play/rec-1", nil
}

func (f *fakeRecording) HandleEgressEnded(_ context.Context, _, _ string, _ int, _ int64, _ bool) error {
	return nil
}

// alreadyRecordingService returns ErrAlreadyRecording on Start.
type alreadyRecordingService struct{ fakeRecording }

func (f *alreadyRecordingService) Start(_ context.Context, _, _ string) (recording.RecordingDTO, error) {
	return recording.RecordingDTO{}, recording.ErrAlreadyRecording
}

// noActiveRecordingService returns ErrNoActiveRecording on Stop.
type noActiveRecordingService struct{ fakeRecording }

func (f *noActiveRecordingService) Stop(_ context.Context, _ string) error {
	return recording.ErrNoActiveRecording
}

// notCompletedService returns ErrNotCompleted on PlaybackURL.
type notCompletedService struct{ fakeRecording }

func (f *notCompletedService) PlaybackURL(_ context.Context, _ string) (string, error) {
	return "", recording.ErrNotCompleted
}

// --- POST /api/rooms/{room}/recording/start ---

func TestStartRecording_201(t *testing.T) {
	h := newTestRouter()
	rec := post(t, h, "/api/rooms/daily/recording/start",
		map[string]string{"sender": "alice"})
	if rec.Code != 201 {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body)
	}
	var got recording.RecordingDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.ID != "rec-1" {
		t.Fatalf("want ID rec-1, got %q", got.ID)
	}
}

func TestStartRecording_MissingSender_400(t *testing.T) {
	h := newTestRouter()
	rec := post(t, h, "/api/rooms/daily/recording/start",
		map[string]string{})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestStartRecording_AlreadyRecording_409(t *testing.T) {
	h := newTestRouterWithRecording(&alreadyRecordingService{})
	rec := post(t, h, "/api/rooms/daily/recording/start",
		map[string]string{"sender": "alice"})
	if rec.Code != 409 {
		t.Fatalf("want 409, got %d: %s", rec.Code, rec.Body)
	}
}

// --- POST /api/rooms/{room}/recording/stop ---

func TestStopRecording_200(t *testing.T) {
	h := newTestRouter()
	rec := post(t, h, "/api/rooms/daily/recording/stop",
		map[string]string{"sender": "alice"})
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
}

func TestStopRecording_NoActive_404(t *testing.T) {
	h := newTestRouterWithRecording(&noActiveRecordingService{})
	rec := post(t, h, "/api/rooms/daily/recording/stop",
		map[string]string{"sender": "alice"})
	if rec.Code != 404 {
		t.Fatalf("want 404, got %d: %s", rec.Code, rec.Body)
	}
}

// --- GET /api/rooms/{room}/recordings ---

func TestListRecordings_200(t *testing.T) {
	h := newTestRouter()
	rec := get(t, h, "/api/rooms/daily/recordings")
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	var got []recording.RecordingDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(got) == 0 {
		t.Fatal("expected at least one recording")
	}
}

// --- GET /api/recordings/{id}/playback ---

func TestPlaybackURL_200(t *testing.T) {
	h := newTestRouter()
	rec := get(t, h, "/api/recordings/rec-1/playback")
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got["url"] == "" {
		t.Fatal("expected non-empty url")
	}
}

func TestPlaybackURL_NotCompleted_409(t *testing.T) {
	h := newTestRouterWithRecording(&notCompletedService{})
	rec := get(t, h, "/api/recordings/rec-1/playback")
	if rec.Code != 409 {
		t.Fatalf("want 409, got %d: %s", rec.Code, rec.Body)
	}
}
