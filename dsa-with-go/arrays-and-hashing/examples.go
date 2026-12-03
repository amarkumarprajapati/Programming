package arrays

import (
	"math"
)

// TwoSum finds two distinct indices whose values add to target.
func TwoSum(values []int, target int) (first, second int, ok bool) {
	seen := make(map[int]int, len(values))
	for index, value := range values {
		if (value >= 0 || target <= math.MaxInt+value) &&
			(value <= 0 || target >= math.MinInt+value) {
			if previous, exists := seen[target-value]; exists {
				return previous, index, true
			}
		}
		seen[value] = index
	}
	return 0, 0, false
}

// CountSubarraySums counts contiguous ranges whose sum equals target.
// Prefix sums, their differences from target, and the count must fit in int64.
func CountSubarraySums(values []int64, target int64) int64 {
	frequencies := map[int64]int64{0: 1}
	var prefix, count int64
	for _, value := range values {
		prefix += value
		count += frequencies[prefix-target]
		frequencies[prefix]++
	}
	return count
}
