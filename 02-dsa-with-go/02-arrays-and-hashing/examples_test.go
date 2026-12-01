package arrays

import (
	"math"
	"testing"
)

func TestTwoSum(t *testing.T) {
	first, second, ok := TwoSum([]int{3, 3}, 6)
	if !ok || first != 0 || second != 1 {
		t.Fatalf("TwoSum = (%d, %d, %t), want (0, 1, true)", first, second, ok)
	}
	if _, _, ok := TwoSum([]int{3}, 6); ok {
		t.Fatal("TwoSum reused a single index")
	}
	if _, _, ok := TwoSum([]int{math.MaxInt, 1}, math.MinInt); ok {
		t.Fatal("TwoSum accepted an overflowing sum")
	}
}

func TestCountSubarraySums(t *testing.T) {
	if got := CountSubarraySums([]int64{1, -1, 1}, 1); got != 3 {
		t.Fatalf("count = %d, want 3", got)
	}
}
