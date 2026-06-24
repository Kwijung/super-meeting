package recording

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestRecordingDTO_WireShape asserts that RecordingDTO marshals to camelCase JSON,
// not PascalCase. This is the regression test for C1 (final review).
func TestRecordingDTO_WireShape(t *testing.T) {
	ts := time.Date(2026, 6, 24, 12, 0, 0, 0, time.UTC)
	dur := int32(90)
	dto := RecordingDTO{
		ID:              "abc-123",
		Room:            "daily",
		Status:          "completed",
		StartedBy:       "alice",
		StartedAt:       ts,
		EndedAt:         nil,
		DurationSeconds: &dur,
	}

	b, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	wire := string(b)

	// Must contain camelCase keys
	for _, want := range []string{"startedBy", "startedAt", "durationSeconds"} {
		if !strings.Contains(wire, `"`+want+`"`) {
			t.Errorf("wire JSON missing camelCase key %q; got: %s", want, wire)
		}
	}

	// Must NOT contain PascalCase keys
	for _, bad := range []string{"StartedBy", "StartedAt", "DurationSeconds", "EndedAt"} {
		if strings.Contains(wire, `"`+bad+`"`) {
			t.Errorf("wire JSON contains PascalCase key %q; got: %s", bad, wire)
		}
	}
}
