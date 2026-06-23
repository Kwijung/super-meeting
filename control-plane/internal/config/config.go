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
}

func Load() (*Config, error) {
	cfg := &Config{
		LiveKitURL:       os.Getenv("LIVEKIT_URL"),
		LiveKitAPIKey:    os.Getenv("LIVEKIT_API_KEY"),
		LiveKitAPISecret: os.Getenv("LIVEKIT_API_SECRET"),
		HTTPAddr:         os.Getenv("HTTP_ADDR"),
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	for name, v := range map[string]string{
		"LIVEKIT_URL":        cfg.LiveKitURL,
		"LIVEKIT_API_KEY":    cfg.LiveKitAPIKey,
		"LIVEKIT_API_SECRET": cfg.LiveKitAPISecret,
	} {
		if v == "" {
			return nil, fmt.Errorf("missing required env %s", name)
		}
	}
	return cfg, nil
}
