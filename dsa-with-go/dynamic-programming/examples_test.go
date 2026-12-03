package dp

import (
	"testing"
)

func TestLongestCommonSubsequence(t *testing.T) {
	if got := LongestCommonSubsequence("abc🙂", "ac🙂"); got != 3 {
		t.Fatalf("LCS = %d, want 3", got)
	}
}
