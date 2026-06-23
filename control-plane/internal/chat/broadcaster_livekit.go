package chat

import (
	"context"

	"github.com/livekit/protocol/livekit"
	lksdk "github.com/livekit/server-sdk-go/v2"
)

type liveKitBroadcaster struct {
	client *lksdk.RoomServiceClient
}

// NewLiveKitBroadcaster returns a Broadcaster backed by LiveKit's RoomService SendData API.
func NewLiveKitBroadcaster(url, apiKey, apiSecret string) Broadcaster {
	return &liveKitBroadcaster{
		client: lksdk.NewRoomServiceClient(url, apiKey, apiSecret),
	}
}

func (b *liveKitBroadcaster) Broadcast(ctx context.Context, room string, payload []byte) error {
	_, err := b.client.SendData(ctx, &livekit.SendDataRequest{
		Room: room,
		Data: payload,
		Kind: livekit.DataPacket_RELIABLE,
	})
	return err
}
