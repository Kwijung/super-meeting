// Package room manages meeting-room lifecycle over LiveKit's RoomService.
package room

import "context"

type RoomType string

const (
	TypeInteractive RoomType = "interactive"
	TypeBroadcast   RoomType = "broadcast"
)

type Room struct {
	Name string
	Type RoomType
}

type Service interface {
	Create(ctx context.Context, name string, t RoomType) (*Room, error)
	List(ctx context.Context) ([]Room, error)
	Delete(ctx context.Context, name string) error
}
