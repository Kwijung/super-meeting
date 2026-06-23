package config

import "testing"

func TestLoad_ReadsEnv(t *testing.T) {
	t.Setenv("LIVEKIT_URL", "ws://localhost:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	t.Setenv("DATABASE_URL", "postgres://localhost/x")
	t.Setenv("MINIO_ENDPOINT", "localhost:9000")
	t.Setenv("MINIO_ACCESS_KEY", "minioadmin")
	t.Setenv("MINIO_SECRET_KEY", "minioadmin")
	t.Setenv("MINIO_BUCKET", "recordings")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LiveKitURL != "ws://localhost:7880" {
		t.Errorf("LiveKitURL got %q, want ws://localhost:7880", cfg.LiveKitURL)
	}
	if cfg.LiveKitAPIKey != "devkey" {
		t.Errorf("LiveKitAPIKey got %q, want devkey", cfg.LiveKitAPIKey)
	}
	if cfg.LiveKitAPISecret != "secret-32-chars-xxxxxxxxxxxxxxxxx" {
		t.Errorf("LiveKitAPISecret got %q, want secret-32-chars-xxxxxxxxxxxxxxxxx", cfg.LiveKitAPISecret)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("default HTTPAddr got %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.DatabaseURL != "postgres://localhost/x" {
		t.Errorf("DatabaseURL got %q, want postgres://localhost/x", cfg.DatabaseURL)
	}
	if cfg.MinIOEndpoint != "localhost:9000" {
		t.Errorf("MinIOEndpoint got %q, want localhost:9000", cfg.MinIOEndpoint)
	}
	if cfg.MinIOAccessKey != "minioadmin" {
		t.Errorf("MinIOAccessKey got %q, want minioadmin", cfg.MinIOAccessKey)
	}
	if cfg.MinIOSecretKey != "minioadmin" {
		t.Errorf("MinIOSecretKey got %q, want minioadmin", cfg.MinIOSecretKey)
	}
	if cfg.MinIOBucket != "recordings" {
		t.Errorf("MinIOBucket got %q, want recordings", cfg.MinIOBucket)
	}
}

func TestLoad_MissingRequiredFails(t *testing.T) {
	base := map[string]string{
		"LIVEKIT_URL":        "ws://localhost:7880",
		"LIVEKIT_API_KEY":    "devkey",
		"LIVEKIT_API_SECRET": "secret-32-chars-xxxxxxxxxxxxxxxxx",
		"DATABASE_URL":       "postgres://localhost/x",
		"MINIO_ENDPOINT":     "localhost:9000",
		"MINIO_ACCESS_KEY":   "minioadmin",
		"MINIO_SECRET_KEY":   "minioadmin",
		"MINIO_BUCKET":       "recordings",
	}
	for _, missing := range []string{"LIVEKIT_URL", "LIVEKIT_API_KEY", "LIVEKIT_API_SECRET", "DATABASE_URL", "MINIO_ENDPOINT", "MINIO_ACCESS_KEY", "MINIO_SECRET_KEY", "MINIO_BUCKET"} {
		t.Run("missing_"+missing, func(t *testing.T) {
			for k, v := range base {
				if k == missing {
					t.Setenv(k, "")
				} else {
					t.Setenv(k, v)
				}
			}
			if _, err := Load(); err == nil {
				t.Fatalf("expected error when %s is missing", missing)
			}
		})
	}
}

func TestLoad_MissingDatabaseURLFails(t *testing.T) {
	t.Setenv("LIVEKIT_URL", "ws://localhost:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("MINIO_ENDPOINT", "localhost:9000")
	t.Setenv("MINIO_ACCESS_KEY", "minioadmin")
	t.Setenv("MINIO_SECRET_KEY", "minioadmin")
	t.Setenv("MINIO_BUCKET", "recordings")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing DATABASE_URL")
	}
}

func TestLoad_MissingMinIOFails(t *testing.T) {
	t.Setenv("LIVEKIT_URL", "ws://localhost:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	t.Setenv("DATABASE_URL", "postgres://localhost/x")
	t.Setenv("MINIO_ENDPOINT", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing MINIO_ENDPOINT")
	}
}
