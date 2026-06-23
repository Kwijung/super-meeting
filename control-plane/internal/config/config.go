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
}

func Load() (*Config, error) {
	cfg := &Config{
		LiveKitURL:       os.Getenv("LIVEKIT_URL"),
		LiveKitAPIKey:    os.Getenv("LIVEKIT_API_KEY"),
		LiveKitAPISecret: os.Getenv("LIVEKIT_API_SECRET"),
		HTTPAddr:         os.Getenv("HTTP_ADDR"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	required := []struct{ name, val string }{
		{"LIVEKIT_URL", cfg.LiveKitURL},
		{"LIVEKIT_API_KEY", cfg.LiveKitAPIKey},
		{"LIVEKIT_API_SECRET", cfg.LiveKitAPISecret},
		{"DATABASE_URL", cfg.DatabaseURL},
	}
	for _, r := range required {
		if r.val == "" {
			return nil, fmt.Errorf("missing required env %s", r.name)
		}
	}
	return cfg, nil
}
