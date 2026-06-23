package api

import (
	"io"
	"log/slog"
	"net/http"
)

func webhookHandler(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Phase 1: signature verification and persistence deferred to Phase 2 — receive and log only.
		payload, _ := io.ReadAll(r.Body)
		logger.Info("livekit webhook", "payload", string(payload))
		w.WriteHeader(http.StatusOK)
	}
}
