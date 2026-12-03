package complexity

import "testing"

func TestSums(t *testing.T) {
	for _, tc := range []struct {
		values []int
		want   int
	}{
		{nil, 0},
		{[]int{2, 3, 5}, 10},
		{[]int{-4, 2, 0, 1}, -1},
	} {
		if got := SumIterative(tc.values); got != tc.want {
			t.Errorf("iterative sum of %v = %d, want %d", tc.values, got, tc.want)
		}
		if got := SumRecursive(tc.values); got != tc.want {
			t.Errorf("recursive sum of %v = %d, want %d", tc.values, got, tc.want)
		}
	}
}
