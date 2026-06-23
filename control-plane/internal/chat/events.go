package chat

import "encoding/json"

type eventType string

const (
	evtCreated  eventType = "message.created"
	evtEdited   eventType = "message.edited"
	evtDeleted  eventType = "message.deleted"
	evtReaction eventType = "reaction.changed"
)

func marshalEvent(t eventType, data any) ([]byte, error) {
	return json.Marshal(struct {
		Type eventType `json:"type"`
		Data any       `json:"data"`
	}{Type: t, Data: data})
}
