package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

func (f *fakeQuerier) GetMessage(_ context.Context, id uuid.UUID) (db.Message, error) {
	for _, m := range f.messages {
		if m.ID == id {
			return m, nil
		}
	}
	return db.Message{}, fmt.Errorf("message not found: %s", id)
}

func (f *fakeQuerier) UpdateMessageBody(_ context.Context, arg db.UpdateMessageBodyParams) (db.Message, error) {
	for i, m := range f.messages {
		if m.ID == arg.ID {
			f.messages[i].Body = arg.Body
			now := time.Now()
			f.messages[i].EditedAt = pgtype.Timestamptz{Time: now, Valid: true}
			return f.messages[i], nil
		}
	}
	return db.Message{}, fmt.Errorf("message not found: %s", arg.ID)
}

func (f *fakeQuerier) SoftDeleteMessage(_ context.Context, id uuid.UUID) (db.Message, error) {
	for i, m := range f.messages {
		if m.ID == id {
			now := time.Now()
			f.messages[i].DeletedAt = pgtype.Timestamptz{Time: now, Valid: true}
			return f.messages[i], nil
		}
	}
	return db.Message{}, fmt.Errorf("message not found: %s", id)
}

func (f *fakeQuerier) AddReaction(_ context.Context, arg db.AddReactionParams) error {
	for _, r := range f.reactions[arg.MessageID] {
		if r.UserIdentity == arg.UserIdentity && r.Emoji == arg.Emoji {
			return nil // ON CONFLICT DO NOTHING
		}
	}
	f.reactions[arg.MessageID] = append(f.reactions[arg.MessageID], db.MessageReaction{
		MessageID:    arg.MessageID,
		UserIdentity: arg.UserIdentity,
		Emoji:        arg.Emoji,
	})
	return nil
}

func (f *fakeQuerier) RemoveReaction(_ context.Context, arg db.RemoveReactionParams) error {
	rxs := f.reactions[arg.MessageID]
	filtered := rxs[:0]
	for _, r := range rxs {
		if !(r.UserIdentity == arg.UserIdentity && r.Emoji == arg.Emoji) {
			filtered = append(filtered, r)
		}
	}
	f.reactions[arg.MessageID] = filtered
	return nil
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

func TestEdit_OwnerOnly(t *testing.T) {
	q := newFakeQuerier()
	b := &fakeBroadcaster{}
	s := NewService(q, b)
	m, _ := s.Create(context.Background(), "daily", "alice", "orig")

	if _, err := s.Edit(context.Background(), m.ID, "bob", "hacked"); err != ErrForbidden {
		t.Fatalf("expected ErrForbidden for non-owner, got %v", err)
	}
	edited, err := s.Edit(context.Background(), m.ID, "alice", "fixed")
	if err != nil || edited.Body != "fixed" || edited.EditedAt == nil {
		t.Fatalf("owner edit failed: %+v err=%v", edited, err)
	}
	// 편집은 message.edited 를 broadcast (create 1 + edit 1 = 2)
	if len(b.calls) != 2 {
		t.Fatalf("expected 2 broadcasts, got %d", len(b.calls))
	}
}

func TestDelete_OwnerOnly_AndToggleReaction(t *testing.T) {
	q := newFakeQuerier()
	b := &fakeBroadcaster{}
	s := NewService(q, b)
	m, _ := s.Create(context.Background(), "daily", "alice", "x")

	if err := s.Delete(context.Background(), m.ID, "bob"); err != ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
	if err := s.Delete(context.Background(), m.ID, "alice"); err != nil {
		t.Fatalf("owner delete: %v", err)
	}
	// 리액션 토글: 추가 후 제거
	if err := s.ToggleReaction(context.Background(), m.ID, "bob", "👍"); err != nil {
		t.Fatalf("react add: %v", err)
	}
	if err := s.ToggleReaction(context.Background(), m.ID, "bob", "👍"); err != nil {
		t.Fatalf("react remove: %v", err)
	}
}

func TestInvalidID_ReturnsErrInvalidID(t *testing.T) {
	q := newFakeQuerier()
	b := &fakeBroadcaster{}
	s := NewService(q, b)
	const badID = "not-a-uuid"

	if _, err := s.Edit(context.Background(), badID, "alice", "body"); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("Edit: want ErrInvalidID, got %v", err)
	}
	if err := s.Delete(context.Background(), badID, "alice"); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("Delete: want ErrInvalidID, got %v", err)
	}
	if err := s.ToggleReaction(context.Background(), badID, "alice", "👍"); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("ToggleReaction: want ErrInvalidID, got %v", err)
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
