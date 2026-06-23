package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebhook_Returns200(t *testing.T) {
	h := newTestRouter()
	body := `{"event":"room_started","room":{"name":"room-a"}}`
	req := httptest.NewRequest("POST", "/webhook/livekit", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/webhook+json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
}
