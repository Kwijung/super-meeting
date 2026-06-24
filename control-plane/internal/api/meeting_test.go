package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/iacloud/super-meeting/control-plane/internal/meeting"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

// fakeMeeting is a meetingService fake that always succeeds.
type fakeMeeting struct {
	meetings map[string]meeting.Meeting
}

func (f *fakeMeeting) Create(_ context.Context, host, title string) (meeting.Meeting, error) {
	m := meeting.Meeting{
		ID:        "test-meet-id",
		CreatedBy: host,
		Title:     title,
		CreatedAt: time.Now(),
	}
	if f.meetings == nil {
		f.meetings = make(map[string]meeting.Meeting)
	}
	f.meetings[m.ID] = m
	return m, nil
}

func (f *fakeMeeting) Get(_ context.Context, id string) (meeting.Meeting, error) {
	if f.meetings == nil {
		return meeting.Meeting{}, meeting.ErrNotFound
	}
	m, ok := f.meetings[id]
	if !ok {
		return meeting.Meeting{}, meeting.ErrNotFound
	}
	return m, nil
}

func (f *fakeMeeting) ListByHost(_ context.Context, host string) ([]meeting.Meeting, error) {
	var result []meeting.Meeting
	for _, m := range f.meetings {
		if m.CreatedBy == host {
			result = append(result, m)
		}
	}
	return result, nil
}

// noMeetingFake is a meetingService fake that always returns ErrNotFound on Get.
type noMeetingFake struct{}

func (f *noMeetingFake) Create(_ context.Context, host, title string) (meeting.Meeting, error) {
	return meeting.Meeting{}, errors.New("not implemented")
}

func (f *noMeetingFake) Get(_ context.Context, _ string) (meeting.Meeting, error) {
	return meeting.Meeting{}, meeting.ErrNotFound
}

func (f *noMeetingFake) ListByHost(_ context.Context, _ string) ([]meeting.Meeting, error) {
	return nil, nil
}

func routerWithMeeting(id string) http.Handler {
	iss := token.NewIssuer("k", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	fm := &fakeMeeting{
		meetings: map[string]meeting.Meeting{
			id: {ID: id, CreatedBy: "alice", Title: "test", CreatedAt: time.Now()},
		},
	}
	return NewRouter(fakeAuth{}, &fakeRooms{}, iss, slog.New(slog.NewTextHandler(io.Discard, nil)), &fakeChat{}, &fakeRecording{}, "devkey", "devsecret-at-least-32-chars-long-xxxxx", fm)
}

func routerWithNoMeeting() http.Handler {
	iss := token.NewIssuer("k", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	return NewRouter(fakeAuth{}, &fakeRooms{}, iss, slog.New(slog.NewTextHandler(io.Discard, nil)), &fakeChat{}, &fakeRecording{}, "devkey", "devsecret-at-least-32-chars-long-xxxxx", &noMeetingFake{})
}

func TestCreateMeeting_201(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/meetings", map[string]string{"host": "alice", "title": "주간"})
	if rec.Code != 201 {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body)
	}
}

func TestGuestToken_404_WhenMeetingMissing(t *testing.T) {
	rec := post(t, routerWithNoMeeting(), "/api/meetings/nope-xxxx-yyy/guest-token", map[string]string{"name": "bob"})
	if rec.Code != 404 {
		t.Fatalf("want 404, got %d", rec.Code)
	}
}

func TestGuestToken_200_WhenExists(t *testing.T) {
	rec := post(t, routerWithMeeting("abc-defg-hij"), "/api/meetings/abc-defg-hij/guest-token", map[string]string{"name": "bob"})
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got["token"] == "" {
		t.Fatalf("expected token, got %s err=%v", rec.Body, err)
	}
}

func TestGuestToken_400_EmptyName(t *testing.T) {
	rec := post(t, routerWithMeeting("abc-defg-hij"), "/api/meetings/abc-defg-hij/guest-token", map[string]string{"name": ""})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestMeetingToken_200_WhenExists(t *testing.T) {
	rec := post(t, routerWithMeeting("abc-defg-hij"), "/api/meetings/abc-defg-hij/token", map[string]string{"identity": "alice"})
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got["token"] == "" {
		t.Fatalf("expected token, got %s err=%v", rec.Body, err)
	}
}

func TestMeetingToken_404_WhenMeetingMissing(t *testing.T) {
	rec := post(t, routerWithNoMeeting(), "/api/meetings/nope-xxxx-yyy/token", map[string]string{"identity": "alice"})
	if rec.Code != 404 {
		t.Fatalf("want 404, got %d", rec.Code)
	}
}

func TestMeetingToken_400_EmptyIdentity(t *testing.T) {
	rec := post(t, routerWithMeeting("abc-defg-hij"), "/api/meetings/abc-defg-hij/token", map[string]string{"identity": ""})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}
