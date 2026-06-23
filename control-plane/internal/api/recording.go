package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/iacloud/super-meeting/control-plane/internal/recording"
)

// recordingService is the subset of recording.Service methods used by HTTP handlers.
type recordingService interface {
	Start(ctx context.Context, room, sender string) (recording.RecordingDTO, error)
	Stop(ctx context.Context, room string) error
	List(ctx context.Context, room string) ([]recording.RecordingDTO, error)
	PlaybackURL(ctx context.Context, id string) (string, error)
	HandleEgressEnded(ctx context.Context, egressID, storageKey string, durationSec int, sizeBytes int64, ok bool) error
}

// Compile-time assertion: *recording.Service must satisfy recordingService.
var _ recordingService = (*recording.Service)(nil)

func startRecordingHandler(rec recordingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		room := chi.URLParam(r, "room")
		var body struct {
			Sender string `json:"sender"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad request"})
			return
		}
		if body.Sender == "" {
			writeJSON(w, 400, map[string]string{"error": "sender required"})
			return
		}
		dto, err := rec.Start(r.Context(), room, body.Sender)
		if err != nil {
			if errors.Is(err, recording.ErrAlreadyRecording) {
				writeJSON(w, 409, map[string]string{"error": "already recording"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, dto)
	}
}

func stopRecordingHandler(rec recordingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		room := chi.URLParam(r, "room")
		if err := rec.Stop(r.Context(), room); err != nil {
			if errors.Is(err, recording.ErrNoActiveRecording) {
				writeJSON(w, 404, map[string]string{"error": "no active recording"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "stopped"})
	}
}

func listRecordingsHandler(rec recordingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		room := chi.URLParam(r, "room")
		dtos, err := rec.List(r.Context(), room)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, dtos)
	}
}

func playbackURLHandler(rec recordingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		url, err := rec.PlaybackURL(r.Context(), id)
		if err != nil {
			if errors.Is(err, recording.ErrNotCompleted) {
				writeJSON(w, 409, map[string]string{"error": "recording not completed"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"url": url})
	}
}
