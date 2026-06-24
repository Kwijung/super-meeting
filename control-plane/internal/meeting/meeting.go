package meeting

import (
	"context"
	"errors"
	"time"

	"github.com/iacloud/super-meeting/control-plane/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ErrNotFound is returned by Get when no meeting with the given id exists.
var ErrNotFound = errors.New("meeting not found")

// Querier is the subset of db.Queries that this package uses.
type Querier interface {
	CreateMeeting(ctx context.Context, arg db.CreateMeetingParams) (db.Meeting, error)
	GetMeeting(ctx context.Context, id string) (db.Meeting, error)
	ListMeetingsByHost(ctx context.Context, createdBy string) ([]db.Meeting, error)
}

// Compile-time assertion: *db.Queries must satisfy Querier.
var _ Querier = (*db.Queries)(nil)

// Meeting is the domain DTO returned by the service.
type Meeting struct {
	ID        string    `json:"id"`
	CreatedBy string    `json:"createdBy"`
	Title     string    `json:"title,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// Service provides meeting operations backed by a Querier.
type Service struct {
	q     Querier
	genID func() string
}

// NewService creates a new Service.
func NewService(q Querier, genID func() string) *Service {
	return &Service{q: q, genID: genID}
}

// Create creates a new meeting for host with an optional title.
func (s *Service) Create(ctx context.Context, host, title string) (Meeting, error) {
	id := s.genID()

	var t pgtype.Text
	if title != "" {
		t = pgtype.Text{String: title, Valid: true}
	}

	row, err := s.q.CreateMeeting(ctx, db.CreateMeetingParams{
		ID:        id,
		CreatedBy: host,
		Title:     t,
	})
	if err != nil {
		return Meeting{}, err
	}
	return toMeeting(row), nil
}

// Get returns the meeting with the given id, or ErrNotFound if it does not exist.
func (s *Service) Get(ctx context.Context, id string) (Meeting, error) {
	row, err := s.q.GetMeeting(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Meeting{}, ErrNotFound
		}
		return Meeting{}, err
	}
	return toMeeting(row), nil
}

// ListByHost returns all meetings created by host, ordered newest-first.
func (s *Service) ListByHost(ctx context.Context, host string) ([]Meeting, error) {
	rows, err := s.q.ListMeetingsByHost(ctx, host)
	if err != nil {
		return nil, err
	}
	meetings := make([]Meeting, len(rows))
	for i, row := range rows {
		meetings[i] = toMeeting(row)
	}
	return meetings, nil
}

// toMeeting converts a db.Meeting row to the domain Meeting DTO.
func toMeeting(row db.Meeting) Meeting {
	var title string
	if row.Title.Valid {
		title = row.Title.String
	}
	var createdAt time.Time
	if row.CreatedAt.Valid {
		createdAt = row.CreatedAt.Time
	}
	return Meeting{
		ID:        row.ID,
		CreatedBy: row.CreatedBy,
		Title:     title,
		CreatedAt: createdAt,
	}
}
