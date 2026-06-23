package chat

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/iacloud/super-meeting/control-plane/internal/db"
)

// Querier is the subset of db.Queries methods that the Service depends on.
// *db.Queries must satisfy this interface.
type Querier interface {
	CreateMessage(ctx context.Context, arg db.CreateMessageParams) (db.Message, error)
	ListMessages(ctx context.Context, arg db.ListMessagesParams) ([]db.Message, error)
	ListReactions(ctx context.Context, messageID uuid.UUID) ([]db.MessageReaction, error)
}

// Compile-time assertion: *db.Queries must satisfy Querier.
var _ Querier = (*db.Queries)(nil)

// MessageDTO is the chat message data transfer object consumed by later tasks.
type MessageDTO struct {
	ID        string
	Room      string
	Sender    string
	Body      string
	CreatedAt time.Time
	EditedAt  *time.Time
	Deleted   bool
	Reactions map[string][]string // emoji -> []identity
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
