package auth

import "testing"

func TestStaticAuth(t *testing.T) {
	a := NewStaticAuth("alice:wonderland,bob:builder")

	if id, ok := a.Authenticate("alice", "wonderland"); !ok || id != "alice" {
		t.Fatalf("alice should authenticate, got id=%q ok=%v", id, ok)
	}
	if _, ok := a.Authenticate("alice", "wrong"); ok {
		t.Fatal("wrong password should fail")
	}
	if _, ok := a.Authenticate("carol", "x"); ok {
		t.Fatal("unknown user should fail")
	}
}
