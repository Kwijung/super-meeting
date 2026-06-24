package meeting

import (
	"context"
	"testing"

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
