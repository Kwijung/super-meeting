package recording

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/iacloud/super-meeting/control-plane/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

// ---------------------------------------------------------------------------
// fakeBroadcaster
// ---------------------------------------------------------------------------

type fakeBroadcaster struct {
	calls []struct {
		room    string
		payload []byte
	}
	err error
}

func (f *fakeBroadcaster) Broadcast(_ context.Context, room string, payload []byte) error {
	f.calls = append(f.calls, struct {
		room    string
		payload []byte
	}{room, payload})
	return f.err
}

// ---------------------------------------------------------------------------
// fakeStorage
// ---------------------------------------------------------------------------

type fakeStorage struct {
	url string
	err error
}

func (f *fakeStorage) PresignedGetURL(_ context.Context, _ string, _ time.Duration) (string, error) {
	return f.url, f.err
}

// ---------------------------------------------------------------------------
// fakeQuerier — implements Querier in-memory
// ---------------------------------------------------------------------------

type fakeRecord struct {
	id       uuid.UUID
	room     string
	egressID string
	status   string
	startedBy string
	storageKey string
	startedAt  time.Time
}

type fakeQuerier struct {
	activeCount int64
	records     []*fakeRecord
	byEgress    map[string]*fakeRecord
	byID        map[uuid.UUID]*fakeRecord
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{
		byEgress: make(map[string]*fakeRecord),
		byID:     make(map[uuid.UUID]*fakeRecord),
	}
}

// seedActive adds an active recording and returns its UUID string.
func (f *fakeQuerier) seedActive(egressID, room string) string {
	id := uuid.New()
	r := &fakeRecord{
		id:        id,
		room:      room,
		egressID:  egressID,
		status:    "active",
		startedAt: time.Now(),
	}
	f.records = append(f.records, r)
	f.byEgress[egressID] = r
	f.byID[id] = r
	return id.String()
}

func (f *fakeQuerier) CountActiveByRoom(_ context.Context, roomName string) (int64, error) {
	if f.activeCount != 0 {
		return f.activeCount, nil
	}
	var count int64
	for _, r := range f.records {
		if r.room == roomName && (r.status == "active" || r.status == "stopping") {
			count++
		}
	}
	return count, nil
}

func (f *fakeQuerier) CreateRecording(_ context.Context, arg db.CreateRecordingParams) (db.Recording, error) {
	r := &fakeRecord{
		id:        arg.ID,
		room:      arg.RoomName,
		egressID:  arg.EgressID,
		status:    "active",
		startedBy: arg.StartedBy,
		startedAt: time.Now(),
	}
	f.records = append(f.records, r)
	f.byEgress[arg.EgressID] = r
	f.byID[arg.ID] = r
	return toDBRecording(r), nil
}

func (f *fakeQuerier) ListRecordingsByRoom(_ context.Context, roomName string) ([]db.Recording, error) {
	var out []db.Recording
	for _, r := range f.records {
		if r.room == roomName {
			out = append(out, toDBRecording(r))
		}
	}
	return out, nil
}

func (f *fakeQuerier) GetRecording(_ context.Context, id uuid.UUID) (db.Recording, error) {
	r, ok := f.byID[id]
	if !ok {
		return db.Recording{}, errNotFound
	}
	return toDBRecording(r), nil
}

func (f *fakeQuerier) GetRecordingByEgressID(_ context.Context, egressID string) (db.Recording, error) {
	r, ok := f.byEgress[egressID]
	if !ok {
		return db.Recording{}, errNotFound
	}
	return toDBRecording(r), nil
}

func (f *fakeQuerier) SetRecordingStatus(_ context.Context, arg db.SetRecordingStatusParams) (db.Recording, error) {
	r, ok := f.byID[arg.ID]
	if !ok {
		return db.Recording{}, errNotFound
	}
	r.status = arg.Status
	return toDBRecording(r), nil
}

func (f *fakeQuerier) CompleteRecording(_ context.Context, arg db.CompleteRecordingParams) (db.Recording, error) {
	r, ok := f.byEgress[arg.EgressID]
	if !ok {
		return db.Recording{}, errNotFound
	}
	r.status = arg.Status
	if arg.StorageKey.Valid {
		r.storageKey = arg.StorageKey.String
	}
	return toDBRecording(r), nil
}

func toDBRecording(r *fakeRecord) db.Recording {
	rec := db.Recording{
		ID:        r.id,
		RoomName:  r.room,
		EgressID:  r.egressID,
		Status:    r.status,
		StartedBy: r.startedBy,
		StartedAt: pgtype.Timestamptz{Time: r.startedAt, Valid: true},
	}
	if r.storageKey != "" {
		rec.StorageKey = pgtype.Text{String: r.storageKey, Valid: true}
	}
	return rec
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestStart_CreatesEgressAndBroadcasts(t *testing.T) {
	q := newFakeQuerier()
	eg := &fakeEgress{}
	b := &fakeBroadcaster{}
	st := &fakeStorage{url: "https://x/playback"}
	s := NewService(q, eg, b, st)

	dto, err := s.Start(context.Background(), "daily", "alice")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if dto.Status != "active" || dto.Room != "daily" {
		t.Fatalf("unexpected dto: %+v", dto)
	}
	if len(eg.started) != 1 {
		t.Fatalf("egress not started")
	}
	if len(b.calls) != 1 {
		t.Fatalf("expected recording.started broadcast")
	}
}

func TestStart_RejectsDuplicate(t *testing.T) {
	q := newFakeQuerier()
	q.activeCount = 1 // simulate existing active recording
	s := NewService(q, &fakeEgress{}, &fakeBroadcaster{}, &fakeStorage{})
	if _, err := s.Start(context.Background(), "daily", "alice"); err != ErrAlreadyRecording {
		t.Fatalf("expected ErrAlreadyRecording, got %v", err)
	}
}

func TestHandleEgressEnded_Completes(t *testing.T) {
	q := newFakeQuerier()
	q.seedActive("eg_1", "daily")
	b := &fakeBroadcaster{}
	s := NewService(q, &fakeEgress{}, b, &fakeStorage{})
	if err := s.HandleEgressEnded(context.Background(), "eg_1", "daily/eg_1.mp4", 120, 999, true); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if q.byEgress["eg_1"].status != "completed" {
		t.Fatalf("expected completed, got %q", q.byEgress["eg_1"].status)
	}
	if len(b.calls) != 1 {
		t.Fatalf("expected recording.ready broadcast, got %d calls", len(b.calls))
	}
}

func TestHandleEgressEnded_FailedPath(t *testing.T) {
	q := newFakeQuerier()
	q.seedActive("eg_1", "daily")
	b := &fakeBroadcaster{}
	s := NewService(q, &fakeEgress{}, b, &fakeStorage{})
	if err := s.HandleEgressEnded(context.Background(), "eg_1", "", 0, 0, false); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if q.byEgress["eg_1"].status != "failed" {
		t.Fatalf("expected failed, got %q", q.byEgress["eg_1"].status)
	}
	if len(b.calls) != 0 {
		t.Fatalf("expected no broadcast on failed egress, got %d calls", len(b.calls))
	}
}

func TestPlaybackURL_RequiresCompleted(t *testing.T) {
	q := newFakeQuerier()
	id := q.seedActive("eg_2", "daily") // active, not completed
	s := NewService(q, &fakeEgress{}, &fakeBroadcaster{}, &fakeStorage{url: "https://x"})
	if _, err := s.PlaybackURL(context.Background(), id); err != ErrNotCompleted {
		t.Fatalf("expected ErrNotCompleted, got %v", err)
	}
}
