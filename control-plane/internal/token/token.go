package token

import (
	"time"

	"github.com/livekit/protocol/auth"
)

// Issuer mints LiveKit access tokens (JWTs) for room participants.
type Issuer struct {
	apiKey    string
	apiSecret string
}

// NewIssuer creates a new Issuer with the given LiveKit API key and secret.
func NewIssuer(apiKey, apiSecret string) *Issuer {
	return &Issuer{apiKey: apiKey, apiSecret: apiSecret}
}

// Issue mints a signed JWT that grants the given identity permission to join
// the specified room. The token expires after ttl.
func (i *Issuer) Issue(identity, room string, ttl time.Duration) (string, error) {
	at := auth.NewAccessToken(i.apiKey, i.apiSecret)
	at.AddGrant(&auth.VideoGrant{
		RoomJoin: true,
		Room:     room,
	}).
		SetIdentity(identity).
		SetValidFor(ttl)
	return at.ToJWT()
}
