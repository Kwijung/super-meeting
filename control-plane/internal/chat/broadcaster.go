package chat

import "context"

// Broadcaster sends a chat event payload to all participants in a room.
type Broadcaster interface {
	Broadcast(ctx context.Context, room string, payload []byte) error
}
