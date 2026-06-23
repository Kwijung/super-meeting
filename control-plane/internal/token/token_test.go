package token

import (
	"testing"
	"time"

	"github.com/livekit/protocol/auth"
)

func TestIssue_ValidJWT(t *testing.T) {
	const key, secret = "devkey", "secret-32-chars-xxxxxxxxxxxxxxxxx"
	iss := NewIssuer(key, secret)

	jwt, err := iss.Issue("user-1", "room-a", time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	if jwt == "" {
		t.Fatal("empty token")
	}

	// 같은 secret 으로 검증되고 grant 가 room-a join 을 허용해야 한다.
	// Note: Verify returns (*jwt.RegisteredClaims, *ClaimGrants, error) in v1.48.0
	v, err := auth.ParseAPIToken(jwt)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	_, grant, err := v.Verify(secret)
	if err != nil {
		t.Fatalf("verify error: %v", err)
	}
	if grant.Identity != "user-1" {
		t.Fatalf("unexpected identity: got %q, want %q", grant.Identity, "user-1")
	}
	if grant.Video == nil || grant.Video.Room != "room-a" || !grant.Video.RoomJoin {
		t.Fatalf("unexpected grant: %+v", grant.Video)
	}
}
