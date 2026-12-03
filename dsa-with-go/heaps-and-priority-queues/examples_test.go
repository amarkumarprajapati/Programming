package heaps

import "testing"

func TestKthLargest(t *testing.T) {
	for _, tc := range []struct {
		values  []int
		k, want int
		valid   bool
	}{
		{[]int{4, 1, 2, 9, 8}, 3, 4, true},
		{[]int{3, 3, 1}, 2, 3, true},
		{[]int{-3, -5}, 1, -3, true},
		{nil, 1, 0, false},
	} {
		if got, ok := KthLargest(tc.values, tc.k); got != tc.want || ok != tc.valid {
			t.Errorf("KthLargest(%v, %d) = (%d, %t), want (%d, %t)",
				tc.values, tc.k, got, ok, tc.want, tc.valid)
		}
	}
}
