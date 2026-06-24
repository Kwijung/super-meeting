package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/iacloud/super-meeting/control-plane/internal/auth"
	"github.com/iacloud/super-meeting/control-plane/internal/room"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

func NewRouter(a auth.Authenticator, rooms room.Service, iss *token.Issuer, logger *slog.Logger, chat chatService, rec recordingService, webhookAPIKey, webhookAPISecret string, meetings meetingService) http.Handler {
	r := chi.NewRouter()
	r.Post("/api/login", loginHandler(a))
	r.Post("/api/rooms", createRoomHandler(rooms))
	r.Post("/api/rooms/{room}/token", tokenHandler(iss))
	r.Post("/webhook/livekit", webhookHandler(logger, rec, webhookAPIKey, webhookAPISecret))
	r.Post("/api/rooms/{room}/messages", postMessageHandler(chat))
	r.Get("/api/rooms/{room}/messages", historyHandler(chat))
	r.Patch("/api/messages/{id}", editMessageHandler(chat))
	r.Delete("/api/messages/{id}", deleteMessageHandler(chat))
	r.Put("/api/messages/{id}/reactions", reactionHandler(chat))
	r.Post("/api/rooms/{room}/recording/start", startRecordingHandler(rec))
	r.Post("/api/rooms/{room}/recording/stop", stopRecordingHandler(rec))
	r.Get("/api/rooms/{room}/recordings", listRecordingsHandler(rec))
	r.Get("/api/recordings/{id}/playback", playbackURLHandler(rec))
	r.Post("/api/meetings", createMeetingHandler(meetings))
	r.Get("/api/meetings/{id}", getMeetingHandler(meetings))
	r.Get("/api/meetings", listMeetingsHandler(meetings))
	r.Post("/api/meetings/{id}/token", meetingTokenHandler(meetings, iss))
	r.Post("/api/meetings/{id}/guest-token", guestTokenHandler(meetings, iss))
	return r
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func loginHandler(a auth.Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Username, Password string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad request"})
			return
		}
		id, ok := a.Authenticate(body.Username, body.Password)
		if !ok {
			writeJSON(w, 401, map[string]string{"error": "invalid credentials"})
			return
		}
		writeJSON(w, 200, map[string]string{"identity": id})
	}
}

func createRoomHandler(rooms room.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name string `json:"name"`
			Type string `json:"type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad request"})
			return
		}
		if body.Name == "" {
			writeJSON(w, 400, map[string]string{"error": "name required"})
			return
		}
		t := room.RoomType(body.Type)
		if t != room.TypeInteractive && t != room.TypeBroadcast {
			t = room.TypeInteractive
		}
		created, err := rooms.Create(r.Context(), body.Name, t)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, map[string]string{"name": created.Name, "type": string(created.Type)})
	}
}

func tokenHandler(iss *token.Issuer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomName := chi.URLParam(r, "room")
		var body struct {
			Identity string `json:"identity"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad request"})
			return
		}
		if body.Identity == "" {
			writeJSON(w, 400, map[string]string{"error": "identity required"})
			return
		}
		jwt, err := iss.Issue(body.Identity, roomName, time.Hour)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"token": jwt})
	}
}
