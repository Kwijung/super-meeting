package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/livekit/protocol/auth"
)

// makeWebhookToken creates a valid LiveKit webhook Authorization token for the given body,
// signed with the provided apiKey and apiSecret.
func makeWebhookToken(t *testing.T, apiKey, apiSecret string, body []byte) string {
	t.Helper()
	sum := sha256.Sum256(body)
	b64 := base64.StdEncoding.EncodeToString(sum[:])
	at := auth.NewAccessToken(apiKey, apiSecret).
		SetValidFor(5 * time.Minute).
		SetSha256(b64)
	tok, err := at.ToJWT()
	if err != nil {
		t.Fatalf("makeWebhookToken: %v", err)
	}
	return tok
}

func TestWebhook_Returns200(t *testing.T) {
	h := newTestRouter()
	body := `{"event":"room_started","room":{"name":"room-a"}}`
	bodyBytes := []byte(body)
	tok := makeWebhookToken(t, "devkey", "devsecret-at-least-32-chars-long-xxxxx", bodyBytes)
	req := httptest.NewRequest("POST", "/webhook/livekit", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/webhook+json")
	req.Header.Set("Authorization", tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestWebhook_RejectsBadSignature(t *testing.T) {
	h := newTestRouter()
	req := httptest.NewRequest("POST", "/webhook/livekit", strings.NewReader(`{"event":"egress_ended"}`))
	req.Header.Set("Authorization", "bogus")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestWebhook_RejectsMissingAuth(t *testing.T) {
	h := newTestRouter()
	req := httptest.NewRequest("POST", "/webhook/livekit", strings.NewReader(`{"event":"egress_ended"}`))
	// No Authorization header set
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

// captureRecording is a recordingService fake that records HandleEgressEnded calls.
type captureRecording struct {
	fakeRecording
	egressEndedCalls []egressEndedCall
}

type egressEndedCall struct {
	egressID    string
	storageKey  string
	durationSec int
	sizeBytes   int64
	ok          bool
}

func (f *captureRecording) HandleEgressEnded(_ context.Context, egressID, storageKey string, durationSec int, sizeBytes int64, ok bool) error {
	f.egressEndedCalls = append(f.egressEndedCalls, egressEndedCall{
		egressID:    egressID,
		storageKey:  storageKey,
		durationSec: durationSec,
		sizeBytes:   sizeBytes,
		ok:          ok,
	})
	return nil
}

func TestWebhook_EgressEnded_Complete(t *testing.T) {
	cap := &captureRecording{}
	h := newTestRouterWithRecording(cap)

	// Build a JSON body matching the LiveKit webhook egress_ended event.
	// The handler parses JSON (or protojson), extracting egress_info fields.
	body := `{"event":"egress_ended","egress_info":{"egress_id":"egress-abc","status":3,"file_results":[{"filename":"room-1/rec-1.mp4","location":"room-1/rec-1.mp4","duration":120,"size":2048}]}}`
	bodyBytes := []byte(body)
	tok := makeWebhookToken(t, "devkey", "devsecret-at-least-32-chars-long-xxxxx", bodyBytes)

	req := httptest.NewRequest("POST", "/webhook/livekit", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(cap.egressEndedCalls) != 1 {
		t.Fatalf("want 1 HandleEgressEnded call, got %d", len(cap.egressEndedCalls))
	}
	call := cap.egressEndedCalls[0]
	if call.egressID != "egress-abc" {
		t.Errorf("want egressID=egress-abc, got %q", call.egressID)
	}
	if !call.ok {
		t.Error("want ok=true for EGRESS_COMPLETE")
	}
	if call.storageKey != "room-1/rec-1.mp4" {
		t.Errorf("want storageKey=room-1/rec-1.mp4, got %q", call.storageKey)
	}
	if call.durationSec != 120 {
		t.Errorf("want durationSec=120, got %d", call.durationSec)
	}
	if call.sizeBytes != 2048 {
		t.Errorf("want sizeBytes=2048, got %d", call.sizeBytes)
	}
}

func TestWebhook_EgressEnded_Failed(t *testing.T) {
	cap := &captureRecording{}
	h := newTestRouterWithRecording(cap)

	// Status 4 = EGRESS_FAILED
	body := `{"event":"egress_ended","egress_info":{"egress_id":"egress-fail","status":4,"file_results":[]}}`
	bodyBytes := []byte(body)
	tok := makeWebhookToken(t, "devkey", "devsecret-at-least-32-chars-long-xxxxx", bodyBytes)

	req := httptest.NewRequest("POST", "/webhook/livekit", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(cap.egressEndedCalls) != 1 {
		t.Fatalf("want 1 HandleEgressEnded call, got %d", len(cap.egressEndedCalls))
	}
	if cap.egressEndedCalls[0].ok {
		t.Error("want ok=false for EGRESS_FAILED")
	}
}
