package config

import "testing"

func TestLoad_ReadsEnv(t *testing.T) {
	t.Setenv("LIVEKIT_URL", "ws://localhost:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "secret-32-chars-xxxxxxxxxxxxxxxxx")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LiveKitAPIKey != "devkey" {
		t.Errorf("got %q, want devkey", cfg.LiveKitAPIKey)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("default HTTPAddr got %q, want :8080", cfg.HTTPAddr)
	}
}

func TestLoad_MissingSecretFails(t *testing.T) {
	t.Setenv("LIVEKIT_URL", "ws://localhost:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing secret, got nil")
	}
}
