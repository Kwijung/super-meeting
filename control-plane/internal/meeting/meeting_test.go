package meeting

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/iacloud/super-meeting/control-plane/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// fakeQuerier is an in-memory implementation of Querier for testing.
type fakeQuerier struct {
	byID    map[string]db.Meeting
	byHost  map[string][]db.Meeting
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{
		byID:   make(map[string]db.Meeting),
		byHost: make(map[string][]db.Meeting),
	}
}

func (f *fakeQuerier) CreateMeeting(_ context.Context, arg db.CreateMeetingParams) (db.Meeting, error) {
	m := db.Meeting{
		ID:        arg.ID,
		CreatedBy: arg.CreatedBy,
		Title:     arg.Title,
		CreatedAt: pgtype.Timestamptz{Valid: true},
	}
	f.byID[arg.ID] = m
	f.byHost[arg.CreatedBy] = append(f.byHost[arg.CreatedBy], m)
	return m, nil
}

func (f *fakeQuerier) GetMeeting(_ context.Context, id string) (db.Meeting, error) {
	m, ok := f.byID[id]
	if !ok {
		return db.Meeting{}, pgx.ErrNoRows
	}
	return m, nil
}

func (f *fakeQuerier) ListMeetingsByHost(_ context.Context, createdBy string) ([]db.Meeting, error) {
	return f.byHost[createdBy], nil
}

func TestCreate_GeneratesIDAndStores(t *testing.T) {
	q := newFakeQuerier()
	s := NewService(q, func() string { return "fix-edid-001" })

	m, err := s.Create(context.Background(), "alice", "주간")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if m.ID != "fix-edid-001" || m.CreatedBy != "alice" || m.Title != "주간" {
		t.Fatalf("unexpected: %+v", m)
	}
	if _, ok := q.byID["fix-edid-001"]; !ok {
		t.Fatal("not stored")
	}
}

func TestGet_NotFound(t *testing.T) {
	s := NewService(newFakeQuerier(), GenerateID)
	if _, err := s.Get(context.Background(), "nope-xxxx-yyy"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestListByHost(t *testing.T) {
	q := newFakeQuerier()
	s := NewService(q, func() string { return "aaa-bbbb-ccc" })
	s.Create(context.Background(), "alice", "")
	got, err := s.ListByHost(context.Background(), "alice")
	if err != nil || len(got) != 1 {
		t.Fatalf("list: %d err=%v", len(got), err)
	}
}

// TestMeeting_WireShape verifies that Meeting serializes to camelCase JSON keys.
// This is a regression guard: without json tags the fields would be PascalCase
// (CreatedBy, CreatedAt) and break the frontend contract.
func TestMeeting_WireShape(t *testing.T) {
	m := Meeting{
		ID:        "abc-123",
		CreatedBy: "alice",
		Title:     "standup",
		CreatedAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	s := string(b)
	if !strings.Contains(s, `"createdBy"`) {
		t.Errorf("want camelCase createdBy, got: %s", s)
	}
	if !strings.Contains(s, `"createdAt"`) {
		t.Errorf("want camelCase createdAt, got: %s", s)
	}
	if strings.Contains(s, `"CreatedBy"`) {
		t.Errorf("must NOT contain PascalCase CreatedBy, got: %s", s)
	}
	if strings.Contains(s, `"CreatedAt"`) {
		t.Errorf("must NOT contain PascalCase CreatedAt, got: %s", s)
	}
}
