package meeting

import (
	"regexp"
	"testing"
)

func TestGenerateID_Format(t *testing.T) {
	re := regexp.MustCompile(`^[a-z0-9]{3}-[a-z0-9]{4}-[a-z0-9]{3}$`)
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		id := GenerateID()
		if !re.MatchString(id) {
			t.Fatalf("bad id format: %q", id)
		}
		if seen[id] {
			t.Fatalf("collision within 200: %q", id)
		}
		seen[id] = true
	}
}
