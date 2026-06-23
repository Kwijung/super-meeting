package recording

import "context"

// EgressController abstracts LiveKit Room Composite Egress operations.
// Implementations must be safe for concurrent use.
type EgressController interface {
	// StartRoomComposite starts recording a room to MinIO; returns the egress id.
	StartRoomComposite(ctx context.Context, room, objectKey string) (egressID string, err error)
	StopEgress(ctx context.Context, egressID string) error
}

// MinIOOutput holds the connection parameters for a MinIO bucket.
type MinIOOutput struct {
	Endpoint, AccessKey, SecretKey, Bucket string
}
