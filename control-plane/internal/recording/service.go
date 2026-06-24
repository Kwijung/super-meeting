package recording

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/iacloud/super-meeting/control-plane/internal/chat"
	"github.com/iacloud/super-meeting/control-plane/internal/db"
	"github.com/iacloud/super-meeting/control-plane/internal/storage"
	"github.com/jackc/pgx/v5/pgtype"
)

// errNotFound is a package-level sentinel for "no row found" from the fake querier.
// Real db implementations return pgx.ErrNoRows; callers should check errors.Is.
var errNotFound = errors.New("recording not found")

// ErrAlreadyRecording is returned by Start when a room already has an active recording.
var ErrAlreadyRecording = errors.New("a recording is already active")

// ErrNotCompleted is returned by PlaybackURL when the recording is not yet completed.
var ErrNotCompleted = errors.New("recording not completed")

// ErrNoActiveRecording is returned by Stop when no active recording exists in the room.
var ErrNoActiveRecording = errors.New("no active recording")

// RecordingDTO is the public representation of a recording returned by Service methods.
type RecordingDTO struct {
	ID              string     `json:"id"`
	Room            string     `json:"room"`
	Status          string     `json:"status"`
	StartedBy       string     `json:"startedBy"`
	StartedAt       time.Time  `json:"startedAt"`
	EndedAt         *time.Time `json:"endedAt,omitempty"`
	DurationSeconds *int32     `json:"durationSeconds,omitempty"`
}

// Querier is the subset of db.Queries methods used by Service.
// *db.Queries satisfies this interface (compile assertion below).
type Querier interface {
	CountActiveByRoom(ctx context.Context, roomName string) (int64, error)
	CreateRecording(ctx context.Context, arg db.CreateRecordingParams) (db.Recording, error)
	ListRecordingsByRoom(ctx context.Context, roomName string) ([]db.Recording, error)
	GetRecording(ctx context.Context, id uuid.UUID) (db.Recording, error)
	GetRecordingByEgressID(ctx context.Context, egressID string) (db.Recording, error)
	SetRecordingStatus(ctx context.Context, arg db.SetRecordingStatusParams) (db.Recording, error)
	CompleteRecording(ctx context.Context, arg db.CompleteRecordingParams) (db.Recording, error)
}

// Compile-time assertion: *db.Queries must satisfy Querier.
var _ Querier = (*db.Queries)(nil)

// Service orchestrates recording lifecycle: egress, DB state, broadcast events.
type Service struct {
	q      Querier
	egress EgressController
	b      chat.Broadcaster
	store  storage.PresignedURLProvider
}

// NewService constructs a Service with the given dependencies.
func NewService(q Querier, egress EgressController, b chat.Broadcaster, store storage.PresignedURLProvider) *Service {
	return &Service{q: q, egress: egress, b: b, store: store}
}

// Start begins a new recording for room. Returns ErrAlreadyRecording if one is active.
func (s *Service) Start(ctx context.Context, room, sender string) (RecordingDTO, error) {
	count, err := s.q.CountActiveByRoom(ctx, room)
	if err != nil {
		return RecordingDTO{}, fmt.Errorf("count active: %w", err)
	}
	if count > 0 {
		return RecordingDTO{}, ErrAlreadyRecording
	}

	id := uuid.New()
	objectKey := fmt.Sprintf("%s/%s.mp4", room, id.String())

	egressID, err := s.egress.StartRoomComposite(ctx, room, objectKey)
	if err != nil {
		return RecordingDTO{}, fmt.Errorf("start egress: %w", err)
	}

	rec, err := s.q.CreateRecording(ctx, db.CreateRecordingParams{
		ID:        id,
		RoomName:  room,
		EgressID:  egressID,
		StartedBy: sender,
	})
	if err != nil {
		return RecordingDTO{}, fmt.Errorf("create recording: %w", err)
	}

	dto := toDTO(rec)

	payload, err := marshalEvent(evtRecordingStarted, dto)
	if err != nil {
		log.Printf("recording: marshal recording.started event: %v", err)
	} else {
		if berr := s.b.Broadcast(ctx, room, payload); berr != nil {
			log.Printf("recording: broadcast recording.started: %v", berr)
		}
	}

	return dto, nil
}

// Stop stops the active recording in room. Returns an error if none is active.
func (s *Service) Stop(ctx context.Context, room string) error {
	recs, err := s.q.ListRecordingsByRoom(ctx, room)
	if err != nil {
		return fmt.Errorf("list recordings: %w", err)
	}

	var active *db.Recording
	for i := range recs {
		if recs[i].Status == "active" || recs[i].Status == "stopping" {
			active = &recs[i]
			break
		}
	}
	if active == nil {
		return fmt.Errorf("no active recording in room %q: %w", room, ErrNoActiveRecording)
	}

	if err := s.egress.StopEgress(ctx, active.EgressID); err != nil {
		return fmt.Errorf("stop egress: %w", err)
	}

	if _, err := s.q.SetRecordingStatus(ctx, db.SetRecordingStatusParams{
		ID:     active.ID,
		Status: "stopping",
	}); err != nil {
		return fmt.Errorf("set status stopping: %w", err)
	}

	return nil
}

// List returns all recordings for a room.
func (s *Service) List(ctx context.Context, room string) ([]RecordingDTO, error) {
	recs, err := s.q.ListRecordingsByRoom(ctx, room)
	if err != nil {
		return nil, fmt.Errorf("list recordings: %w", err)
	}
	dtos := make([]RecordingDTO, len(recs))
	for i, r := range recs {
		dtos[i] = toDTO(r)
	}
	return dtos, nil
}

// PlaybackURL returns a presigned download URL for a completed recording.
// Returns ErrNotCompleted if the recording has not yet completed.
func (s *Service) PlaybackURL(ctx context.Context, id string) (string, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return "", fmt.Errorf("invalid id: %w", err)
	}

	rec, err := s.q.GetRecording(ctx, uid)
	if err != nil {
		return "", fmt.Errorf("get recording: %w", err)
	}

	if rec.Status != "completed" {
		return "", ErrNotCompleted
	}

	if !rec.StorageKey.Valid {
		return "", fmt.Errorf("recording %s has no storage key", id)
	}

	url, err := s.store.PresignedGetURL(ctx, rec.StorageKey.String, time.Hour)
	if err != nil {
		return "", fmt.Errorf("presign: %w", err)
	}
	return url, nil
}

// HandleEgressEnded is called when LiveKit signals egress completion.
// ok=true → "completed"; ok=false → "failed".
func (s *Service) HandleEgressEnded(ctx context.Context, egressID, storageKey string, durationSec int, sizeBytes int64, ok bool) error {
	status := "completed"
	if !ok {
		status = "failed"
	}

	arg := db.CompleteRecordingParams{
		EgressID: egressID,
		Status:   status,
		StorageKey: pgtype.Text{
			String: storageKey,
			Valid:  storageKey != "",
		},
		DurationSeconds: pgtype.Int4{
			Int32: int32(durationSec),
			Valid: ok,
		},
		SizeBytes: pgtype.Int8{
			Int64: sizeBytes,
			Valid: ok,
		},
	}

	rec, err := s.q.CompleteRecording(ctx, arg)
	if err != nil {
		return fmt.Errorf("complete recording: %w", err)
	}

	if ok {
		dto := toDTO(rec)
		payload, merr := marshalEvent(evtRecordingReady, dto)
		if merr != nil {
			log.Printf("recording: marshal recording.ready event: %v", merr)
		} else {
			if berr := s.b.Broadcast(ctx, rec.RoomName, payload); berr != nil {
				log.Printf("recording: broadcast recording.ready: %v", berr)
			}
		}
	}

	return nil
}

// toDTO converts a db.Recording to a RecordingDTO.
func toDTO(r db.Recording) RecordingDTO {
	dto := RecordingDTO{
		ID:        r.ID.String(),
		Room:      r.RoomName,
		Status:    r.Status,
		StartedBy: r.StartedBy,
	}
	if r.StartedAt.Valid {
		dto.StartedAt = r.StartedAt.Time
	}
	if r.EndedAt.Valid {
		t := r.EndedAt.Time
		dto.EndedAt = &t
	}
	if r.DurationSeconds.Valid {
		v := r.DurationSeconds.Int32
		dto.DurationSeconds = &v
	}
	return dto
}
