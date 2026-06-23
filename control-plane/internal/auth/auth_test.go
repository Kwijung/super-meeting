package auth

import "testing"

func TestStaticAuth(t *testing.T) {
	a := NewStaticAuth("alice:wonderland,bob:builder")

	if id, ok := a.Authenticate("alice", "wonderland"); !ok || id != "alice" {
		t.Fatalf("alice should authenticate, got id=%q ok=%v", id, ok)
	}
	if id, ok := a.Authenticate("bob", "builder"); !ok || id != "bob" {
		t.Fatalf("bob should authenticate, got id=%q ok=%v", id, ok)
	}
	if _, ok := a.Authenticate("alice", "wrong"); ok {
		t.Fatal("wrong password should fail")
	}
	if _, ok := a.Authenticate("carol", "x"); ok {
		t.Fatal("unknown user should fail")
	}
}

func TestStaticAuth_ParsingEdges(t *testing.T) {
	// leading/trailing spaces around an entry are trimmed; empty pairs skipped
	a := NewStaticAuth(" alice:wonderland , ,bob:builder")
	if _, ok := a.Authenticate("alice", "wonderland"); !ok {
		t.Error("alice should authenticate despite surrounding spaces")
	}
	if _, ok := a.Authenticate("bob", "builder"); !ok {
		t.Error("bob should authenticate after an empty pair")
	}
}
