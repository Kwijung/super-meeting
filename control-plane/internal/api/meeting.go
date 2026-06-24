package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/iacloud/super-meeting/control-plane/internal/meeting"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

// meetingService is the subset of *meeting.Service used by this package.
type meetingService interface {
	Create(ctx context.Context, host, title string) (meeting.Meeting, error)
	Get(ctx context.Context, id string) (meeting.Meeting, error)
	ListByHost(ctx context.Context, host string) ([]meeting.Meeting, error)
}

// Compile-time assertion: *meeting.Service must satisfy meetingService.
var _ meetingService = (*meeting.Service)(nil)

func createMeetingHandler(svc meetingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Host  string `json:"host"`
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
			return
		}
		if body.Host == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "host required"})
			return
		}
		m, err := svc.Create(r.Context(), body.Host, body.Title)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, m)
	}
}

func getMeetingHandler(svc meetingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		m, err := svc.Get(r.Context(), id)
		if err != nil {
			if errors.Is(err, meeting.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, m)
	}
}

func listMeetingsHandler(svc meetingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host := r.URL.Query().Get("host")
		meetings, err := svc.ListByHost(r.Context(), host)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if meetings == nil {
			meetings = []meeting.Meeting{}
		}
		writeJSON(w, http.StatusOK, meetings)
	}
}

func meetingTokenHandler(svc meetingService, iss *token.Issuer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var body struct {
			Identity string `json:"identity"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
			return
		}
		if body.Identity == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "identity required"})
			return
		}
		if _, err := svc.Get(r.Context(), id); err != nil {
			if errors.Is(err, meeting.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		jwt, err := iss.Issue(body.Identity, id, time.Hour)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"token": jwt})
	}
}

func guestTokenHandler(svc meetingService, iss *token.Issuer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var body struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
			return
		}
		if body.Name == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name required"})
			return
		}
		if _, err := svc.Get(r.Context(), id); err != nil {
			if errors.Is(err, meeting.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		jwt, err := iss.Issue(body.Name, id, time.Hour)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"token": jwt})
	}
}
