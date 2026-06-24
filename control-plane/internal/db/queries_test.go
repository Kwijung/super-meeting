package db

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func newQueries(t *testing.T) (*Queries, func()) {
	url := testURL(t) // from db_test.go
	if err := Migrate(url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := Connect(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	// 테스트 격리: 각 테스트 시작 시 정리
	pool.Exec(context.Background(), "TRUNCATE messages, recordings, meetings CASCADE")
	return New(pool), func() { pool.Close() }
}

func TestCreateAndListMessages(t *testing.T) {
	q, done := newQueries(t)
	defer done()
	ctx := context.Background()

	m, err := q.CreateMessage(ctx, CreateMessageParams{
		ID: uuid.New(), RoomName: "daily", SenderIdentity: "alice", Body: "hi",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if m.Body != "hi" || m.SenderIdentity != "alice" {
		t.Fatalf("unexpected message: %+v", m)
	}

	msgs, err := q.ListMessages(ctx, ListMessagesParams{RoomName: "daily", Limit: 50})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("want 1 message, got %d", len(msgs))
	}
}

func TestEditDeleteAndReactions(t *testing.T) {
	q, done := newQueries(t)
	defer done()
	ctx := context.Background()
	m, err := q.CreateMessage(ctx, CreateMessageParams{
		ID: uuid.New(), RoomName: "daily", SenderIdentity: "alice", Body: "orig",
	})
	if err != nil {
		t.Fatalf("setup create: %v", err)
	}

	edited, err := q.UpdateMessageBody(ctx, UpdateMessageBodyParams{ID: m.ID, Body: "new"})
	if err != nil || edited.Body != "new" || !edited.EditedAt.Valid {
		t.Fatalf("edit failed: %+v err=%v", edited, err)
	}
	deleted, err := q.SoftDeleteMessage(ctx, m.ID)
	if err != nil || !deleted.DeletedAt.Valid {
		t.Fatalf("delete failed: %+v err=%v", deleted, err)
	}
	if err := q.AddReaction(ctx, AddReactionParams{MessageID: m.ID, UserIdentity: "bob", Emoji: "👍"}); err != nil {
		t.Fatalf("add reaction: %v", err)
	}
	// 멱등: 중복 추가는 ON CONFLICT DO NOTHING
	if err := q.AddReaction(ctx, AddReactionParams{MessageID: m.ID, UserIdentity: "bob", Emoji: "👍"}); err != nil {
		t.Fatalf("dup reaction: %v", err)
	}
	rs, err := q.ListReactions(ctx, m.ID)
	if err != nil {
		t.Fatalf("list reactions: %v", err)
	}
	if len(rs) != 1 {
		t.Fatalf("want 1 reaction, got %d", len(rs))
	}
}
