package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/webhook"
)

func webhookHandler(logger *slog.Logger, rec recordingService, apiKey, apiSecret string) http.HandlerFunc {
	provider := auth.NewSimpleKeyProvider(apiKey, apiSecret)
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := webhook.ReceiveWebhookEvent(r, provider)
		if err != nil {
			logger.Warn("livekit webhook: signature verification failed", "err", err)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		switch event.Event {
		case webhook.EventEgressEnded:
			handleEgressEnded(r.Context(), logger, rec, event)
		case webhook.EventEgressStarted, webhook.EventEgressUpdated:
			logger.Info("livekit webhook: egress event", "event", event.Event)
		default:
			logger.Info("livekit webhook: event received", "event", event.Event)
		}

		w.WriteHeader(http.StatusOK)
	}
}

func handleEgressEnded(ctx context.Context, logger *slog.Logger, rec recordingService, event *livekit.WebhookEvent) {
	info := event.EgressInfo
	if info == nil {
		logger.Warn("livekit webhook: egress_ended missing EgressInfo")
		return
	}

	egressID := info.GetEgressId()
	ok := info.GetStatus() == livekit.EgressStatus_EGRESS_COMPLETE

	// Extract file info from the first FileResult.
	var storageKey string
	var durationSec int
	var sizeBytes int64

	if results := info.GetFileResults(); len(results) > 0 {
		f := results[0]
		// Filename is the bucket-relative object key that MinIO presigning needs.
		// Location may be a full URI (e.g. s3://bucket/room/uuid.mp4), so use it only as fallback.
		storageKey = f.GetFilename()
		if storageKey == "" {
			storageKey = f.GetLocation()
		}
		// Duration is in seconds per the LiveKit proto definition.
		durationSec = int(f.GetDuration())
		sizeBytes = f.GetSize()
	}

	if err := rec.HandleEgressEnded(ctx, egressID, storageKey, durationSec, sizeBytes, ok); err != nil {
		logger.Error("livekit webhook: HandleEgressEnded failed", "egressID", egressID, "err", err)
	}
}
