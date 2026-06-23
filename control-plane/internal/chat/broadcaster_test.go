package chat

import (
	"context"
	"testing"
)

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

func TestFakeBroadcaster_RecordsCall(t *testing.T) {
	var b Broadcaster = &fakeBroadcaster{}
	if err := b.Broadcast(context.Background(), "daily", []byte(`{"type":"x"}`)); err != nil {
		t.Fatal(err)
	}
	if got := b.(*fakeBroadcaster).calls; len(got) != 1 || got[0].room != "daily" {
		t.Fatalf("unexpected calls: %+v", got)
	}
}
