package search

import (
	"slices"
	"testing"
)

func TestLowerBound(t *testing.T) {
	values := []int{1, 2, 2, 4}
	for _, tc := range []struct{ target, want int }{{0, 0}, {2, 1}, {3, 3}, {5, 4}} {
		if got := LowerBound(values, tc.target); got != tc.want {
			t.Errorf("LowerBound(%v, %d) = %d, want %d", values, tc.target, got, tc.want)
		}
	}
}

func TestMergeSort(t *testing.T) {
	values := []int{4, 1, 2, 2, -1}
	MergeSort(values)
	if !slices.Equal(values, []int{-1, 1, 2, 2, 4}) {
		t.Fatalf("sorted values = %v", values)
	}
	MergeSort(nil)
}
