package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/iacloud/super-meeting/control-plane/internal/api"
	"github.com/iacloud/super-meeting/control-plane/internal/auth"
	"github.com/iacloud/super-meeting/control-plane/internal/config"
	"github.com/iacloud/super-meeting/control-plane/internal/room"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "err", err)
		os.Exit(1)
	}

	a := auth.NewStaticAuth(os.Getenv("AUTH_USERS"))
	rooms := room.NewLiveKitService(cfg.LiveKitURL, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)
	iss := token.NewIssuer(cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)

	handler := api.NewRouter(a, rooms, iss, logger)

	logger.Info("listening", "addr", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, handler); err != nil {
		logger.Error("server", "err", err)
		os.Exit(1)
	}
}
