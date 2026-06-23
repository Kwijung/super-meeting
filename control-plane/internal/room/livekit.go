package room

import (
	"context"

	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/livekit/protocol/livekit"
)

type liveKitService struct {
	client *lksdk.RoomServiceClient
}

// NewLiveKitService returns a Service backed by LiveKit's RoomService API.
func NewLiveKitService(url, apiKey, apiSecret string) Service {
	return &liveKitService{
		client: lksdk.NewRoomServiceClient(url, apiKey, apiSecret),
	}
}

func (s *liveKitService) Create(ctx context.Context, name string, t RoomType) (*Room, error) {
	// RoomType has no native LiveKit concept; store it in the room's Metadata.
	_, err := s.client.CreateRoom(ctx, &livekit.CreateRoomRequest{
		Name:     name,
		Metadata: string(t),
	})
	if err != nil {
		return nil, err
	}
	return &Room{Name: name, Type: t}, nil
}

func (s *liveKitService) List(ctx context.Context) ([]Room, error) {
	resp, err := s.client.ListRooms(ctx, &livekit.ListRoomsRequest{})
	if err != nil {
		return nil, err
	}
	rooms := make([]Room, 0, len(resp.Rooms))
	for _, r := range resp.Rooms {
		t := RoomType(r.Metadata)
		if t == "" {
			t = TypeInteractive
		}
		rooms = append(rooms, Room{Name: r.Name, Type: t})
	}
	return rooms, nil
}

func (s *liveKitService) Delete(ctx context.Context, name string) error {
	_, err := s.client.DeleteRoom(ctx, &livekit.DeleteRoomRequest{Room: name})
	return err
}
