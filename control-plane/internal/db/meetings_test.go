package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestMeetingCRUD(t *testing.T) {
	q, done := newQueries(t)
	defer done()
	ctx := context.Background()

	m, err := q.CreateMeeting(ctx, CreateMeetingParams{
		ID: "abc-defg-hij", CreatedBy: "alice",
		Title: pgtype.Text{String: "주간회의", Valid: true},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if m.ID != "abc-defg-hij" || m.CreatedBy != "alice" || !m.Title.Valid {
		t.Fatalf("unexpected meeting: %+v", m)
	}
	// Round-trip assert: title content
	if m.Title.String != "주간회의" {
		t.Fatalf("unexpected title: got %q, want %q", m.Title.String, "주간회의")
	}

	got, err := q.GetMeeting(ctx, "abc-defg-hij")
	if err != nil || got.ID != m.ID {
		t.Fatalf("get: %+v err=%v", got, err)
	}
	// Round-trip assert: CreatedBy and Title after get
	if got.CreatedBy != "alice" {
		t.Fatalf("unexpected CreatedBy: got %q, want %q", got.CreatedBy, "alice")
	}
	if got.Title.String != "주간회의" {
		t.Fatalf("unexpected title: got %q, want %q", got.Title.String, "주간회의")
	}

	// Insert second meeting to verify DESC ordering
	m2, err := q.CreateMeeting(ctx, CreateMeetingParams{
		ID: "xyz-1234-abc", CreatedBy: "alice",
		Title: pgtype.Text{String: "주간회의2", Valid: true},
	})
	if err != nil {
		t.Fatalf("create second meeting: %v", err)
	}

	list, err := q.ListMeetingsByHost(ctx, "alice")
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %d err=%v", len(list), err)
	}
	// Assert DESC ordering by created_at: most recently created is list[0]
	if list[0].ID != m2.ID {
		t.Fatalf("unexpected DESC order: list[0].ID=%q (want %q), list[1].ID=%q", list[0].ID, m2.ID, list[1].ID)
	}
}
