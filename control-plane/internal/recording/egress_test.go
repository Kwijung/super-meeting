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

func TestNormalizeEndpoint(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"localhost:9000", "http://localhost:9000"},
		{"minio:9000", "http://minio:9000"},
		{"http://minio:9000", "http://minio:9000"},
		{"https://minio.example.com", "https://minio.example.com"},
		{"http://localhost:9000", "http://localhost:9000"},
	}
	for _, tc := range tests {
		got := normalizeEndpoint(tc.input)
		if got != tc.want {
			t.Errorf("normalizeEndpoint(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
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
