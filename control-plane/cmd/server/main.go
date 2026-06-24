package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/iacloud/super-meeting/control-plane/internal/api"
	"github.com/iacloud/super-meeting/control-plane/internal/auth"
	"github.com/iacloud/super-meeting/control-plane/internal/chat"
	"github.com/iacloud/super-meeting/control-plane/internal/config"
	dbpkg "github.com/iacloud/super-meeting/control-plane/internal/db"
	"github.com/iacloud/super-meeting/control-plane/internal/meeting"
	"github.com/iacloud/super-meeting/control-plane/internal/recording"
	"github.com/iacloud/super-meeting/control-plane/internal/room"
	"github.com/iacloud/super-meeting/control-plane/internal/storage"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "err", err)
		os.Exit(1)
	}

	if err := dbpkg.Migrate(cfg.DatabaseURL); err != nil {
		logger.Error("migrate", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := dbpkg.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	a := auth.NewStaticAuth(os.Getenv("AUTH_USERS"))
	rooms := room.NewLiveKitService(cfg.LiveKitURL, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)
	iss := token.NewIssuer(cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)
	broadcaster := chat.NewLiveKitBroadcaster(cfg.LiveKitURL, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)
	chatSvc := chat.NewService(dbpkg.New(pool), broadcaster)

	minioOut := recording.MinIOOutput{
		Endpoint:  cfg.MinIOEndpoint,
		AccessKey: cfg.MinIOAccessKey,
		SecretKey: cfg.MinIOSecretKey,
		Bucket:    cfg.MinIOBucket,
	}
	egress := recording.NewLiveKitEgress(cfg.LiveKitURL, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret, minioOut)
	store, err := storage.NewMinIOStorage(cfg.MinIOEndpoint, cfg.MinIOAccessKey, cfg.MinIOSecretKey, cfg.MinIOBucket, false)
	if err != nil {
		logger.Error("minio init", "err", err)
		os.Exit(1)
	}
	recSvc := recording.NewService(dbpkg.New(pool), egress, broadcaster, store)
	meetingSvc := meeting.NewService(dbpkg.New(pool), meeting.GenerateID)

	handler := api.NewRouter(a, rooms, iss, logger, chatSvc, recSvc, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret, meetingSvc)

	logger.Info("listening", "addr", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, handler); err != nil {
		logger.Error("server", "err", err)
		os.Exit(1)
	}
}
