package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/iacloud/super-meeting/control-plane/internal/chat"
)

// chatService is the subset of chat.Service methods used by HTTP handlers.
// Defining it here allows test fakes to be injected without importing the real DB.
type chatService interface {
	Create(ctx context.Context, room, sender, body string) (chat.MessageDTO, error)
	History(ctx context.Context, room string, limit int) ([]chat.MessageDTO, error)
	Edit(ctx context.Context, id, sender, body string) (chat.MessageDTO, error)
	Delete(ctx context.Context, id, sender string) error
	ToggleReaction(ctx context.Context, id, user, emoji string) error
}

// Compile-time assertion: *chat.Service must satisfy chatService.
var _ chatService = (*chat.Service)(nil)

func postMessageHandler(cs chatService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		room := chi.URLParam(r, "room")
		var body struct {
			Sender string `json:"sender"`
			Body   string `json:"body"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad request"})
			return
		}
		if body.Sender == "" {
			writeJSON(w, 400, map[string]string{"error": "sender required"})
			return
		}
		if body.Body == "" {
			writeJSON(w, 400, map[string]string{"error": "body required"})
			return
		}
		msg, err := cs.Create(r.Context(), room, body.Sender, body.Body)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, msg)
	}
}

func historyHandler(cs chatService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		room := chi.URLParam(r, "room")
		limit := 50
		if lq := r.URL.Query().Get("limit"); lq != "" {
			if n, err := strconv.Atoi(lq); err == nil && n > 0 {
				limit = n
			}
		}
		msgs, err := cs.History(r.Context(), room, limit)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, msgs)
	}
}

func editMessageHandler(cs chatService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var body struct {
			Sender string `json:"sender"`
			Body   string `json:"body"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad request"})
			return
		}
		if body.Sender == "" {
			writeJSON(w, 400, map[string]string{"error": "sender required"})
			return
		}
		if body.Body == "" {
			writeJSON(w, 400, map[string]string{"error": "body required"})
			return
		}
		msg, err := cs.Edit(r.Context(), id, body.Sender, body.Body)
		if err != nil {
			if errors.Is(err, chat.ErrForbidden) {
				writeJSON(w, 403, map[string]string{"error": "forbidden"})
				return
			}
			if errors.Is(err, chat.ErrInvalidID) {
				writeJSON(w, 400, map[string]string{"error": "invalid message id"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, msg)
	}
}

func deleteMessageHandler(cs chatService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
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
		if err := cs.Delete(r.Context(), id, body.Sender); err != nil {
			if errors.Is(err, chat.ErrForbidden) {
				writeJSON(w, 403, map[string]string{"error": "forbidden"})
				return
			}
			if errors.Is(err, chat.ErrInvalidID) {
				writeJSON(w, 400, map[string]string{"error": "invalid message id"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		w.WriteHeader(204)
	}
}

func reactionHandler(cs chatService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var body struct {
			User  string `json:"user"`
			Emoji string `json:"emoji"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad request"})
			return
		}
		if body.User == "" {
			writeJSON(w, 400, map[string]string{"error": "user required"})
			return
		}
		if body.Emoji == "" {
			writeJSON(w, 400, map[string]string{"error": "emoji required"})
			return
		}
		if err := cs.ToggleReaction(r.Context(), id, body.User, body.Emoji); err != nil {
			if errors.Is(err, chat.ErrInvalidID) {
				writeJSON(w, 400, map[string]string{"error": "invalid message id"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		w.WriteHeader(204)
	}
}
