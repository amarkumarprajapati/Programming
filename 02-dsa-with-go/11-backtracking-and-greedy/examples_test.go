package backtracking

import (
	"slices"
	"testing"
)

func TestSubsets(t *testing.T) {
	got := Subsets([]int{1, 2})
	want := [][]int{{}, {1}, {1, 2}, {2}}
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Fatalf("subsets = %v, want %v", got, want)
	}
}

func TestMaxNonOverlapping(t *testing.T) {
	input := []Interval{{-3, 3}, {0, 1}, {1, 3}, {-3, 0}}
	want := []Interval{{-3, 0}, {0, 1}, {1, 3}}
	if got := MaxNonOverlapping(input); !slices.Equal(got, want) {
		t.Fatalf("schedule = %v, want %v", got, want)
	}
}
