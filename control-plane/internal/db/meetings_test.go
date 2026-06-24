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

	got, err := q.GetMeeting(ctx, "abc-defg-hij")
	if err != nil || got.ID != m.ID {
		t.Fatalf("get: %+v err=%v", got, err)
	}

	list, err := q.ListMeetingsByHost(ctx, "alice")
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %d err=%v", len(list), err)
	}
}
