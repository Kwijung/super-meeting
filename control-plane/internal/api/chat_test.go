package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iacloud/super-meeting/control-plane/internal/chat"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

// fakeChat is a chatService fake for happy-path tests.
type fakeChat struct{}

func (f *fakeChat) Create(_ context.Context, room, sender, body string) (chat.MessageDTO, error) {
	return chat.MessageDTO{ID: "msg-1", Room: room, Sender: sender, Body: body}, nil
}

func (f *fakeChat) History(_ context.Context, room string, _ int) ([]chat.MessageDTO, error) {
	return []chat.MessageDTO{
		{ID: "msg-1", Room: room, Sender: "alice", Body: "hi"},
	}, nil
}

func (f *fakeChat) Edit(_ context.Context, id, sender, body string) (chat.MessageDTO, error) {
	return chat.MessageDTO{ID: id, Sender: sender, Body: body}, nil
}

func (f *fakeChat) Delete(_ context.Context, _, _ string) error {
	return nil
}

func (f *fakeChat) ToggleReaction(_ context.Context, _, _, _ string) error {
	return nil
}

// forbiddenChat returns ErrForbidden for mutating operations.
type forbiddenChat struct{ fakeChat }

// invalidIDChat returns ErrInvalidID for mutating operations.
type invalidIDChat struct{ fakeChat }

func (f *invalidIDChat) Edit(_ context.Context, _, _, _ string) (chat.MessageDTO, error) {
	return chat.MessageDTO{}, chat.ErrInvalidID
}

func (f *invalidIDChat) Delete(_ context.Context, _, _ string) error {
	return chat.ErrInvalidID
}

func (f *invalidIDChat) ToggleReaction(_ context.Context, _, _, _ string) error {
	return chat.ErrInvalidID
}

func (f *forbiddenChat) Edit(_ context.Context, _, _, _ string) (chat.MessageDTO, error) {
	return chat.MessageDTO{}, chat.ErrForbidden
}

func (f *forbiddenChat) Delete(_ context.Context, _, _ string) error {
	return chat.ErrForbidden
}

func newTestRouterWithChat(cs chatService) http.Handler {
	iss := token.NewIssuer("k", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	return NewRouter(fakeAuth{}, &fakeRooms{}, iss, slog.New(slog.NewTextHandler(io.Discard, nil)), cs, &fakeRecording{}, "devkey", "devsecret-at-least-32-chars-long-xxxxx", &fakeMeeting{})
}

func routerWithForbidden() http.Handler {
	return newTestRouterWithChat(&forbiddenChat{})
}

// patch sends a PATCH request.
func patch(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("PATCH", path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// del sends a DELETE request.
func del(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("DELETE", path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// put sends a PUT request.
func put(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("PUT", path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// get sends a GET request.
func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// --- POST /api/rooms/{room}/messages ---

func TestPostMessage_201(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms/daily/messages",
		map[string]string{"sender": "alice", "body": "hi"})
	if rec.Code != 201 {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body)
	}
}

func TestPostMessage_MissingSender_400(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms/daily/messages",
		map[string]string{"body": "hi"})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestPostMessage_MissingBody_400(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms/daily/messages",
		map[string]string{"sender": "alice"})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestPostMessage_BadJSON_400(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/rooms/daily/messages",
		bytes.NewBufferString("{not-json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

// --- GET /api/rooms/{room}/messages ---

func TestGetHistory_200(t *testing.T) {
	rec := get(t, newTestRouter(), "/api/rooms/daily/messages")
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	var got []chat.MessageDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(got) == 0 {
		t.Fatal("expected at least one message")
	}
}

// --- PATCH /api/messages/{id} ---

func TestEditMessage_200(t *testing.T) {
	rec := patch(t, newTestRouter(), "/api/messages/msg-1",
		map[string]string{"sender": "alice", "body": "edited"})
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
}

func TestEditMessage_MissingSender_400(t *testing.T) {
	rec := patch(t, newTestRouter(), "/api/messages/msg-1",
		map[string]string{"body": "edited"})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestEditMessage_MissingBody_400(t *testing.T) {
	rec := patch(t, newTestRouter(), "/api/messages/msg-1",
		map[string]string{"sender": "alice"})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestEditMessage_BadJSON_400(t *testing.T) {
	req := httptest.NewRequest("PATCH", "/api/messages/msg-1",
		bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestEditMessage_Forbidden_403(t *testing.T) {
	rec := patch(t, routerWithForbidden(), "/api/messages/abc",
		map[string]string{"sender": "bob", "body": "x"})
	if rec.Code != 403 {
		t.Fatalf("want 403, got %d: %s", rec.Code, rec.Body)
	}
}

// --- DELETE /api/messages/{id} ---

func TestDeleteMessage_204(t *testing.T) {
	rec := del(t, newTestRouter(), "/api/messages/msg-1",
		map[string]string{"sender": "alice"})
	if rec.Code != 204 {
		t.Fatalf("want 204, got %d: %s", rec.Code, rec.Body)
	}
}

func TestDeleteMessage_MissingSender_400(t *testing.T) {
	rec := del(t, newTestRouter(), "/api/messages/msg-1",
		map[string]string{})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestDeleteMessage_BadJSON_400(t *testing.T) {
	req := httptest.NewRequest("DELETE", "/api/messages/msg-1",
		bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestDeleteMessage_Forbidden_403(t *testing.T) {
	rec := del(t, routerWithForbidden(), "/api/messages/abc",
		map[string]string{"sender": "bob"})
	if rec.Code != 403 {
		t.Fatalf("want 403, got %d: %s", rec.Code, rec.Body)
	}
}

// --- PUT /api/messages/{id}/reactions ---

func TestToggleReaction_204(t *testing.T) {
	rec := put(t, newTestRouter(), "/api/messages/msg-1/reactions",
		map[string]string{"user": "alice", "emoji": "👍"})
	if rec.Code != 204 {
		t.Fatalf("want 204, got %d: %s", rec.Code, rec.Body)
	}
}

func TestToggleReaction_MissingUser_400(t *testing.T) {
	rec := put(t, newTestRouter(), "/api/messages/msg-1/reactions",
		map[string]string{"emoji": "👍"})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestToggleReaction_MissingEmoji_400(t *testing.T) {
	rec := put(t, newTestRouter(), "/api/messages/msg-1/reactions",
		map[string]string{"user": "alice"})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestToggleReaction_BadJSON_400(t *testing.T) {
	req := httptest.NewRequest("PUT", "/api/messages/msg-1/reactions",
		bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

// --- ErrInvalidID → 400 ---

func routerWithInvalidID() http.Handler {
	return newTestRouterWithChat(&invalidIDChat{})
}

func TestEditMessage_InvalidID_400(t *testing.T) {
	rec := patch(t, routerWithInvalidID(), "/api/messages/not-a-uuid",
		map[string]string{"sender": "alice", "body": "x"})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestDeleteMessage_InvalidID_400(t *testing.T) {
	rec := del(t, routerWithInvalidID(), "/api/messages/not-a-uuid",
		map[string]string{"sender": "alice"})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}

func TestToggleReaction_InvalidID_400(t *testing.T) {
	rec := put(t, routerWithInvalidID(), "/api/messages/not-a-uuid/reactions",
		map[string]string{"user": "alice", "emoji": "👍"})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body)
	}
}
