package windows

import (
	"testing"
)

func TestLongestUniqueSubstring(t *testing.T) {
	if got := LongestUniqueSubstring("é🙂éa"); got != 3 {
		t.Fatalf("longest window = %d, want 3 code points", got)
	}
}
