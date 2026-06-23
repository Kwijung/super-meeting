package chat

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/iacloud/super-meeting/control-plane/internal/db"
)

// ErrForbidden is returned when the caller is not the message owner.
var ErrForbidden = errors.New("not message owner")

// ErrInvalidID is returned when the supplied message id is not a valid UUID.
var ErrInvalidID = errors.New("invalid message id")

// Querier is the subset of db.Queries methods that the Service depends on.
// *db.Queries must satisfy this interface.
type Querier interface {
	CreateMessage(ctx context.Context, arg db.CreateMessageParams) (db.Message, error)
	ListMessages(ctx context.Context, arg db.ListMessagesParams) ([]db.Message, error)
	ListReactions(ctx context.Context, messageID uuid.UUID) ([]db.MessageReaction, error)
	GetMessage(ctx context.Context, id uuid.UUID) (db.Message, error)
	UpdateMessageBody(ctx context.Context, arg db.UpdateMessageBodyParams) (db.Message, error)
	SoftDeleteMessage(ctx context.Context, id uuid.UUID) (db.Message, error)
	AddReaction(ctx context.Context, arg db.AddReactionParams) error
	RemoveReaction(ctx context.Context, arg db.RemoveReactionParams) error
}

// Compile-time assertion: *db.Queries must satisfy Querier.
var _ Querier = (*db.Queries)(nil)

// MessageDTO is the chat message data transfer object consumed by later tasks.
type MessageDTO struct {
	ID        string              `json:"id"`
	Room      string              `json:"room"`
	Sender    string              `json:"sender"`
	Body      string              `json:"body"`
	CreatedAt time.Time           `json:"createdAt"`
	EditedAt  *time.Time          `json:"editedAt,omitempty"`
	Deleted   bool                `json:"deleted"`
	Reactions map[string][]string `json:"reactions"` // emoji -> []identity
}

// Service ties DB queries to the broadcaster.
type Service struct {
	q Querier
	b Broadcaster
}

// NewService creates a new Service.
func NewService(q Querier, b Broadcaster) *Service {
	return &Service{q: q, b: b}
}

// Create persists a new message then broadcasts a message.created event.
// Broadcast failure is logged but does NOT fail the request (DB-first consistency).
func (s *Service) Create(ctx context.Context, room, sender, body string) (MessageDTO, error) {
	id := uuid.New()
	row, err := s.q.CreateMessage(ctx, db.CreateMessageParams{
		ID:             id,
		RoomName:       room,
		SenderIdentity: sender,
		Body:           body,
	})
	if err != nil {
		return MessageDTO{}, err
	}

	dto := messageToDTO(row, nil)

	payload, err := marshalEvent(evtCreated, dto)
	if err != nil {
		log.Printf("chat: marshal event: %v", err)
	} else {
		if berr := s.b.Broadcast(ctx, room, payload); berr != nil {
			log.Printf("chat: broadcast message.created: %v", berr)
		}
	}

	return dto, nil
}

// History returns up to limit messages for room in ascending time order.
func (s *Service) History(ctx context.Context, room string, limit int) ([]MessageDTO, error) {
	rows, err := s.q.ListMessages(ctx, db.ListMessagesParams{
		RoomName: room,
		Limit:    int32(limit),
	})
	if err != nil {
		return nil, err
	}

	// rows come back newest-first (ORDER BY created_at DESC); reverse to ascending.
	dtos := make([]MessageDTO, len(rows))
	for i, row := range rows {
		rxRows, rxErr := s.q.ListReactions(ctx, row.ID)
		if rxErr != nil {
			return nil, rxErr
		}
		dtos[len(rows)-1-i] = messageToDTO(row, rxRows)
	}

	return dtos, nil
}

// Edit updates the body of a message. Only the original sender may edit.
// On success it broadcasts a message.edited event (DB-first).
func (s *Service) Edit(ctx context.Context, id, sender, body string) (MessageDTO, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return MessageDTO{}, ErrInvalidID
	}

	msg, err := s.q.GetMessage(ctx, uid)
	if err != nil {
		return MessageDTO{}, err
	}
	// NOTE: `sender` is supplied by the client and not yet tied to an authenticated
	// principal (Phase 1/2 static-auth limitation; see docs/superpowers/specs/2026-06-23-chat-design.md §5).
	// SSO will derive identity from the token instead of the request body.
	if msg.SenderIdentity != sender {
		return MessageDTO{}, ErrForbidden
	}

	updated, err := s.q.UpdateMessageBody(ctx, db.UpdateMessageBodyParams{
		ID:   uid,
		Body: body,
	})
	if err != nil {
		return MessageDTO{}, err
	}

	rxRows, err := s.q.ListReactions(ctx, uid)
	if err != nil {
		return MessageDTO{}, err
	}
	dto := messageToDTO(updated, rxRows)

	payload, err := marshalEvent(evtEdited, dto)
	if err != nil {
		log.Printf("chat: marshal event: %v", err)
	} else {
		if berr := s.b.Broadcast(ctx, dto.Room, payload); berr != nil {
			log.Printf("chat: broadcast message.edited: %v", berr)
		}
	}

	return dto, nil
}

// Delete soft-deletes a message. Only the original sender may delete.
// On success it broadcasts a message.deleted event (DB-first).
func (s *Service) Delete(ctx context.Context, id, sender string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return ErrInvalidID
	}

	msg, err := s.q.GetMessage(ctx, uid)
	if err != nil {
		return err
	}
	// NOTE: `sender` is supplied by the client and not yet tied to an authenticated
	// principal (Phase 1/2 static-auth limitation; see docs/superpowers/specs/2026-06-23-chat-design.md §5).
	// SSO will derive identity from the token instead of the request body.
	if msg.SenderIdentity != sender {
		return ErrForbidden
	}

	deleted, err := s.q.SoftDeleteMessage(ctx, uid)
	if err != nil {
		return err
	}

	payload, err := marshalEvent(evtDeleted, struct {
		ID string `json:"id"`
	}{ID: deleted.ID.String()})
	if err != nil {
		log.Printf("chat: marshal event: %v", err)
	} else {
		if berr := s.b.Broadcast(ctx, deleted.RoomName, payload); berr != nil {
			log.Printf("chat: broadcast message.deleted: %v", berr)
		}
	}

	return nil
}

// ToggleReaction adds or removes a (user, emoji) reaction on a message.
// If the reaction already exists it is removed; otherwise it is added.
// On success it broadcasts a reaction.changed event (DB-first).
func (s *Service) ToggleReaction(ctx context.Context, id, user, emoji string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return ErrInvalidID
	}

	// Fetch the message first to confirm it exists and get the room name for broadcast.
	// If this fails, it's a legitimate pre-mutation error; the caller should receive it.
	msg, err := s.q.GetMessage(ctx, uid)
	if err != nil {
		return err
	}

	rxRows, err := s.q.ListReactions(ctx, uid)
	if err != nil {
		return err
	}

	exists := false
	for _, r := range rxRows {
		if r.UserIdentity == user && r.Emoji == emoji {
			exists = true
			break
		}
	}

	if exists {
		if err := s.q.RemoveReaction(ctx, db.RemoveReactionParams{
			MessageID:    uid,
			UserIdentity: user,
			Emoji:        emoji,
		}); err != nil {
			return err
		}
	} else {
		if err := s.q.AddReaction(ctx, db.AddReactionParams{
			MessageID:    uid,
			UserIdentity: user,
			Emoji:        emoji,
		}); err != nil {
			return err
		}
	}

	// Re-aggregate reactions after the change.
	updatedRx, err := s.q.ListReactions(ctx, uid)
	if err != nil {
		return err
	}
	reactions := make(map[string][]string)
	for _, r := range updatedRx {
		reactions[r.Emoji] = append(reactions[r.Emoji], r.UserIdentity)
	}

	payload, err := marshalEvent(evtReaction, struct {
		ID        string              `json:"id"`
		Reactions map[string][]string `json:"reactions"`
	}{ID: id, Reactions: reactions})
	if err != nil {
		log.Printf("chat: marshal event: %v", err)
	} else {
		if berr := s.b.Broadcast(ctx, msg.RoomName, payload); berr != nil {
			log.Printf("chat: broadcast reaction.changed: %v", berr)
		}
	}

	return nil
}

// messageToDTO converts a sqlc db.Message (and its reactions) to a MessageDTO.
func messageToDTO(m db.Message, reactions []db.MessageReaction) MessageDTO {
	dto := MessageDTO{
		ID:        m.ID.String(),
		Room:      m.RoomName,
		Sender:    m.SenderIdentity,
		Body:      m.Body,
		Reactions: make(map[string][]string),
	}

	// created_at is NOT NULL (schema default now()), so Valid is always true here.
	if m.CreatedAt.Valid {
		dto.CreatedAt = m.CreatedAt.Time
	}

	if m.EditedAt.Valid {
		t := m.EditedAt.Time
		dto.EditedAt = &t
	}

	if m.DeletedAt.Valid {
		dto.Deleted = true
	}

	for _, r := range reactions {
		dto.Reactions[r.Emoji] = append(dto.Reactions[r.Emoji], r.UserIdentity)
	}

	return dto
}
