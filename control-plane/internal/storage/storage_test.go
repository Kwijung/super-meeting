package storage

import (
	"context"
	"testing"
	"time"
)

type fakeStorage struct{ url string }

func (f *fakeStorage) PresignedGetURL(_ context.Context, _ string, _ time.Duration) (string, error) {
	return f.url, nil
}

func TestFakeStorage_SatisfiesInterface(t *testing.T) {
	var s PresignedURLProvider = &fakeStorage{url: "https://example/x"}
	got, err := s.PresignedGetURL(context.Background(), "k", time.Hour)
	if err != nil || got != "https://example/x" {
		t.Fatalf("got %q err=%v", got, err)
	}
}
