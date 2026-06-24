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

	"github.com/iacloud/super-meeting/control-plane/internal/room"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

type fakeAuth struct{}

func (fakeAuth) Authenticate(u, p string) (string, bool) {
	return u, u == "alice" && p == "pw"
}

type fakeRooms struct{ created []room.Room }

func (f *fakeRooms) Create(_ context.Context, name string, t room.RoomType) (*room.Room, error) {
	r := room.Room{Name: name, Type: t}
	f.created = append(f.created, r)
	return &r, nil
}
func (f *fakeRooms) List(context.Context) ([]room.Room, error) { return f.created, nil }
func (f *fakeRooms) Delete(context.Context, string) error      { return nil }

func newTestRouter() http.Handler {
	iss := token.NewIssuer("k", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	return NewRouter(fakeAuth{}, &fakeRooms{}, iss, slog.New(slog.NewTextHandler(io.Discard, nil)), &fakeChat{}, &fakeRecording{}, "devkey", "devsecret-at-least-32-chars-long-xxxxx", &fakeMeeting{})
}

func post(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestLogin_OK(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/login",
		map[string]string{"username": "alice", "password": "pw"})
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if got["identity"] != "alice" {
		t.Fatalf("want identity alice, got %q", got["identity"])
	}
}

func TestLogin_BadCreds(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/login",
		map[string]string{"username": "alice", "password": "nope"})
	if rec.Code != 401 {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestCreateRoom_DefaultsToInteractive(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms",
		map[string]string{"name": "room-a"})
	if rec.Code != 201 {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if got["type"] != "interactive" {
		t.Fatalf("want interactive, got %q", got["type"])
	}
}

func TestCreateRoom_InvalidTypeDefaultsToInteractive(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms",
		map[string]string{"name": "r", "type": "garbage"})
	if rec.Code != 201 {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if got["type"] != "interactive" {
		t.Fatalf("want type interactive, got %q", got["type"])
	}
}

func TestIssueToken_OK(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms/room-a/token",
		map[string]string{"identity": "alice"})
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if got["token"] == "" {
		t.Fatal("empty token in response")
	}
}

func TestIssueToken_MissingIdentity(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms/room-a/token",
		map[string]string{})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}
