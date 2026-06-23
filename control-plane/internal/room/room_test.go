package room

import (
	"context"
	"errors"
	"testing"
)

// fakeService 는 Service 계약이 핸들러에서 모킹 가능함을 보증하기 위한 테스트 더블.
type fakeService struct {
	created []Room
	delErr  error
}

func (f *fakeService) Create(_ context.Context, name string, t RoomType) (*Room, error) {
	r := Room{Name: name, Type: t}
	f.created = append(f.created, r)
	return &r, nil
}
func (f *fakeService) List(context.Context) ([]Room, error) { return f.created, nil }
func (f *fakeService) Delete(_ context.Context, name string) error {
	return f.delErr
}

func TestFakeService_SatisfiesInterface(t *testing.T) {
	var s Service = &fakeService{}
	r, err := s.Create(context.Background(), "room-a", TypeInteractive)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if r.Name != "room-a" || r.Type != TypeInteractive {
		t.Fatalf("unexpected room: %+v", r)
	}
	got, err := s.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 room, got %d", len(got))
	}
}

func TestFakeService_DeleteError(t *testing.T) {
	var s Service = &fakeService{delErr: errors.New("boom")}
	if err := s.Delete(context.Background(), "x"); err == nil {
		t.Fatal("expected delete error")
	}
}

func TestFakeService_BroadcastRoomType(t *testing.T) {
	var s Service = &fakeService{}
	r, err := s.Create(context.Background(), "lecture-1", TypeBroadcast)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if r.Type != TypeBroadcast {
		t.Fatalf("want broadcast, got %q", r.Type)
	}
	got, err := s.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 1 || got[0].Type != TypeBroadcast {
		t.Fatalf("expected one broadcast room, got %+v", got)
	}
}
