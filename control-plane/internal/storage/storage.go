package storage

import (
	"context"
	"time"
)

// PresignedURLProvider issues time-limited download URLs for stored objects.
type PresignedURLProvider interface {
	PresignedGetURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error)
}
