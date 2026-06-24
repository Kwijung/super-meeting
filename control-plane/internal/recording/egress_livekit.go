package recording

import (
	"context"
	"strings"

	"github.com/livekit/protocol/livekit"
	lksdk "github.com/livekit/server-sdk-go/v2"
)

// normalizeEndpoint ensures the endpoint has an http:// or https:// scheme.
// LiveKit Egress's AWS S3 client requires a full URI for custom endpoints;
// a bare host:port causes a silent upload failure.
// If the endpoint already has a scheme it is returned unchanged (https:// passes through for TLS MinIO).
func normalizeEndpoint(endpoint string) string {
	if strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://") {
		return endpoint
	}
	return "http://" + endpoint
}

type liveKitEgress struct {
	client *lksdk.EgressClient
	minio  MinIOOutput
}

// NewLiveKitEgress returns an EgressController backed by a LiveKit Egress service.
// minio must describe a reachable MinIO instance; path-style access is enforced.
func NewLiveKitEgress(url, apiKey, apiSecret string, minio MinIOOutput) EgressController {
	return &liveKitEgress{
		client: lksdk.NewEgressClient(url, apiKey, apiSecret),
		minio:  minio,
	}
}

// StartRoomComposite starts a Room Composite Egress that writes an MP4 to MinIO.
// objectKey becomes the S3 object path (e.g. "recordings/room/2026-06-23.mp4").
func (e *liveKitEgress) StartRoomComposite(ctx context.Context, room, objectKey string) (string, error) {
	req := &livekit.RoomCompositeEgressRequest{
		RoomName: room,
		Layout:   "grid",
		FileOutputs: []*livekit.EncodedFileOutput{
			{
				FileType: livekit.EncodedFileType_MP4,
				Filepath: objectKey,
				// EncodedFileOutput.Output is a oneof; use the S3 wrapper.
				Output: &livekit.EncodedFileOutput_S3{
					S3: &livekit.S3Upload{
						Endpoint:       normalizeEndpoint(e.minio.Endpoint),
						AccessKey:      e.minio.AccessKey,
						Secret:         e.minio.SecretKey,
						Bucket:         e.minio.Bucket,
						ForcePathStyle: true, // required for MinIO path-style access
					},
				},
			},
		},
	}

	info, err := e.client.StartRoomCompositeEgress(ctx, req)
	if err != nil {
		return "", err
	}
	return info.EgressId, nil
}

// StopEgress stops a running egress by its ID.
func (e *liveKitEgress) StopEgress(ctx context.Context, egressID string) error {
	_, err := e.client.StopEgress(ctx, &livekit.StopEgressRequest{EgressId: egressID})
	return err
}
