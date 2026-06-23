package db

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestRecordingLifecycle(t *testing.T) {
	q, done := newQueries(t)
	defer done()
	ctx := context.Background()

	// Create a recording (status defaults to 'active').
	r, err := q.CreateRecording(ctx, CreateRecordingParams{
		ID:        uuid.New(),
		RoomName:  "daily",
		EgressID:  "eg_1",
		StartedBy: "alice",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if r.Status != "active" {
		t.Fatalf("want active, got %q", r.Status)
	}

	// CountActiveByRoom should be 1.
	n, err := q.CountActiveByRoom(ctx, "daily")
	if err != nil {
		t.Fatalf("count err: %v", err)
	}
	if n != 1 {
		t.Fatalf("active count: want 1, got %d", n)
	}

	// GetRecordingByEgressID should return the same record.
	got, err := q.GetRecordingByEgressID(ctx, "eg_1")
	if err != nil {
		t.Fatalf("get by egress: %v", err)
	}
	if got.ID != r.ID {
		t.Fatalf("id mismatch: want %v, got %v", r.ID, got.ID)
	}

	// Test SetRecordingStatus transition to 'stopping'.
	// The stopping status should still count as active by CountActiveByRoom.
	_, err = q.SetRecordingStatus(ctx, SetRecordingStatusParams{ID: r.ID, Status: "stopping"})
	if err != nil {
		t.Fatalf("set status to stopping: %v", err)
	}
	nStopping, err := q.CountActiveByRoom(ctx, "daily")
	if err != nil {
		t.Fatalf("count after stopping: %v", err)
	}
	if nStopping != 1 {
		t.Fatalf("stopping should still count as active: want 1, got %d", nStopping)
	}

	// CompleteRecording sets status + nullable fields.
	completed, err := q.CompleteRecording(ctx, CompleteRecordingParams{
		EgressID:        "eg_1",
		Status:          "completed",
		StorageKey:      pgtype.Text{String: "daily/eg_1.mp4", Valid: true},
		DurationSeconds: pgtype.Int4{Int32: 120, Valid: true},
		SizeBytes:       pgtype.Int8{Int64: 999, Valid: true},
	})
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if completed.Status != "completed" {
		t.Fatalf("want completed, got %q", completed.Status)
	}
	if !completed.StorageKey.Valid {
		t.Fatalf("storage_key should be set, got invalid")
	}
	if completed.StorageKey.String != "daily/eg_1.mp4" {
		t.Fatalf("storage_key: want daily/eg_1.mp4, got %q", completed.StorageKey.String)
	}
	if !completed.DurationSeconds.Valid || completed.DurationSeconds.Int32 != 120 {
		t.Fatalf("duration_seconds: want 120, got %+v", completed.DurationSeconds)
	}
	if !completed.SizeBytes.Valid || completed.SizeBytes.Int64 != 999 {
		t.Fatalf("size_bytes: want 999, got %+v", completed.SizeBytes)
	}
	if !completed.EndedAt.Valid {
		t.Fatalf("ended_at should be set after CompleteRecording")
	}

	// After completion, CountActiveByRoom should be 0.
	n, err = q.CountActiveByRoom(ctx, "daily")
	if err != nil {
		t.Fatalf("count after complete err: %v", err)
	}
	if n != 0 {
		t.Fatalf("active count after complete: want 0, got %d", n)
	}
}
