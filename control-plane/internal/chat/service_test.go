package chat

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/iacloud/super-meeting/control-plane/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

// fakeQuerier is an in-memory implementation of Querier for unit tests.
type fakeQuerier struct {
	created   []db.CreateMessageParams
	messages  []db.Message
	reactions map[uuid.UUID][]db.MessageReaction
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{
		reactions: make(map[uuid.UUID][]db.MessageReaction),
	}
}

func (f *fakeQuerier) CreateMessage(_ context.Context, arg db.CreateMessageParams) (db.Message, error) {
	f.created = append(f.created, arg)
	msg := db.Message{
		ID:             arg.ID,
		RoomName:       arg.RoomName,
		SenderIdentity: arg.SenderIdentity,
		Body:           arg.Body,
		CreatedAt:      pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.messages = append(f.messages, msg)
	return msg, nil
}

func (f *fakeQuerier) ListMessages(_ context.Context, arg db.ListMessagesParams) ([]db.Message, error) {
	var result []db.Message
	for _, m := range f.messages {
		if m.RoomName == arg.RoomName {
			result = append(result, m)
		}
	}
	// return newest first (matches real query ORDER BY created_at DESC)
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	limit := int(arg.Limit)
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (f *fakeQuerier) ListReactions(_ context.Context, messageID uuid.UUID) ([]db.MessageReaction, error) {
	return f.reactions[messageID], nil
}

// Tests

func TestCreate_PersistsAndBroadcasts(t *testing.T) {
	q := newFakeQuerier()
	b := &fakeBroadcaster{}
	s := NewService(q, b)

	msg, err := s.Create(context.Background(), "daily", "alice", "hello @bob")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if msg.Body != "hello @bob" || msg.Sender != "alice" || msg.Room != "daily" {
		t.Fatalf("unexpected dto: %+v", msg)
	}
	if len(q.created) != 1 {
		t.Fatalf("expected 1 persisted message, got %d", len(q.created))
	}
	if len(b.calls) != 1 {
		t.Fatalf("expected 1 broadcast, got %d", len(b.calls))
	}
	var env struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(b.calls[0].payload, &env); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	if env.Type != "message.created" {
		t.Fatalf("expected message.created event, got %q", env.Type)
	}
}

func TestHistory_ReturnsDTOs(t *testing.T) {
	q := newFakeQuerier()
	b := &fakeBroadcaster{}
	s := NewService(q, b)

	// Create two messages in room "daily"
	_, err := s.Create(context.Background(), "daily", "alice", "first")
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	_, err = s.Create(context.Background(), "daily", "bob", "second")
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	history, err := s.History(context.Background(), "daily", 10)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) != 2 {
		t.Fatalf("expected 2 messages in history, got %d", len(history))
	}
	// History should be ascending order (oldest first)
	if history[0].Body != "first" {
		t.Fatalf("expected first message first, got %q", history[0].Body)
	}
}

func TestCreate_BroadcastFailureDoesNotFail(t *testing.T) {
	q := newFakeQuerier()
	b := &fakeBroadcaster{err: context.DeadlineExceeded}
	s := NewService(q, b)

	msg, err := s.Create(context.Background(), "daily", "alice", "hello")
	if err != nil {
		t.Fatalf("create should succeed even when broadcast fails: %v", err)
	}
	if msg.Body != "hello" {
		t.Fatalf("unexpected dto: %+v", msg)
	}
}
