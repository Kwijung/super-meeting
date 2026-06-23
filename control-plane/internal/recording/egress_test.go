package recording

import (
	"context"
	"testing"
)

type fakeEgress struct {
	started []string
	stopped []string
	id      string
}

func (f *fakeEgress) StartRoomComposite(_ context.Context, room, objectKey string) (string, error) {
	f.started = append(f.started, room+"|"+objectKey)
	if f.id == "" {
		f.id = "eg_fake"
	}
	return f.id, nil
}

func (f *fakeEgress) StopEgress(_ context.Context, egressID string) error {
	f.stopped = append(f.stopped, egressID)
	return nil
}

func TestFakeEgress_SatisfiesInterface(t *testing.T) {
	var e EgressController = &fakeEgress{}
	id, err := e.StartRoomComposite(context.Background(), "daily", "daily/x.mp4")
	if err != nil || id != "eg_fake" {
		t.Fatalf("start: id=%q err=%v", id, err)
	}
	if err := e.StopEgress(context.Background(), id); err != nil {
		t.Fatalf("stop: %v", err)
	}
}
