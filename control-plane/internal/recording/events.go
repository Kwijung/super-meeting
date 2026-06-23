package recording

import "encoding/json"

type eventType string

const (
	evtRecordingStarted eventType = "recording.started"
	evtRecordingReady   eventType = "recording.ready"
)

func marshalEvent(t eventType, data any) ([]byte, error) {
	return json.Marshal(struct {
		Type eventType `json:"type"`
		Data any       `json:"data"`
	}{Type: t, Data: data})
}
