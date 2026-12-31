package khqr

import (
	"strings"
	"testing"
)

func TestUniqueID(t *testing.T) {
	t.Parallel()

	t.Run("timestamp_encoding", func(t *testing.T) {
		t.Parallel()
		id := generateUniqueID(1793750000000)
		if !strings.HasPrefix(id, "0VZxQCKu") || !uniqueIDRegex.MatchString(id) {
			t.Errorf("got %q, want 14 letters or digits starting 0VZxQCKu", id)
		}
	})

	t.Run("random_part_differs", func(t *testing.T) {
		t.Parallel()
		seen := map[string]bool{}
		for range 50 {
			seen[generateUniqueID(1793750000000)[uniqueIDTimestampLength:]] = true
		}
		if len(seen) < 45 {
			t.Errorf("random part repeated too often: %d distinct of 50", len(seen))
		}
	})
}
