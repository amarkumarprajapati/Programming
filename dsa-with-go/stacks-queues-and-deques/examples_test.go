package queues

import (
	"slices"
	"testing"
)

func TestNextWarmerDays(t *testing.T) {
	got := NextWarmerDays([]int{73, 73, 71, 74})
	if !slices.Equal(got, []int{3, 2, 1, 0}) {
		t.Fatalf("waits = %v, want [3 2 1 0]", got)
	}
}
