package config

import (
	"fmt"
	"os"
)

type Config struct {
	LiveKitURL       string
	LiveKitAPIKey    string
	LiveKitAPISecret string
	HTTPAddr         string
	DatabaseURL      string
	MinIOEndpoint    string
	MinIOAccessKey   string
	MinIOSecretKey   string
	MinIOBucket      string
}

func Load() (*Config, error) {
	cfg := &Config{
		LiveKitURL:       os.Getenv("LIVEKIT_URL"),
		LiveKitAPIKey:    os.Getenv("LIVEKIT_API_KEY"),
		LiveKitAPISecret: os.Getenv("LIVEKIT_API_SECRET"),
		HTTPAddr:         os.Getenv("HTTP_ADDR"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		MinIOEndpoint:    os.Getenv("MINIO_ENDPOINT"),
		MinIOAccessKey:   os.Getenv("MINIO_ACCESS_KEY"),
		MinIOSecretKey:   os.Getenv("MINIO_SECRET_KEY"),
		MinIOBucket:      os.Getenv("MINIO_BUCKET"),
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	required := []struct{ name, val string }{
		{"LIVEKIT_URL", cfg.LiveKitURL},
		{"LIVEKIT_API_KEY", cfg.LiveKitAPIKey},
		{"LIVEKIT_API_SECRET", cfg.LiveKitAPISecret},
		{"DATABASE_URL", cfg.DatabaseURL},
		{"MINIO_ENDPOINT", cfg.MinIOEndpoint},
		{"MINIO_ACCESS_KEY", cfg.MinIOAccessKey},
		{"MINIO_SECRET_KEY", cfg.MinIOSecretKey},
		{"MINIO_BUCKET", cfg.MinIOBucket},
	}
	for _, r := range required {
		if r.val == "" {
			return nil, fmt.Errorf("missing required env %s", r.name)
		}
	}
	return cfg, nil
}
