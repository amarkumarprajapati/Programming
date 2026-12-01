package search

// LowerBound returns the first index with a value >= target in a sorted slice.
func LowerBound(values []int, target int) int {
	left, right := 0, len(values)
	for left < right {
		middle := left + (right-left)/2
		if values[middle] < target {
			left = middle + 1
		} else {
			right = middle
		}
	}
	return left
}

// MergeSort sorts values in place using O(n) scratch space.
func MergeSort(values []int) {
	scratch := make([]int, len(values))
	var sortRange func(int, int)
	sortRange = func(start, end int) {
		if end-start < 2 {
			return
		}
		middle := start + (end-start)/2
		sortRange(start, middle)
		sortRange(middle, end)
		left, right := start, middle
		for index := start; index < end; index++ {
			if right == end || (left < middle && values[left] <= values[right]) {
				scratch[index] = values[left]
				left++
			} else {
				scratch[index] = values[right]
				right++
			}
		}
		copy(values[start:end], scratch[start:end])
	}
	sortRange(0, len(values))
}
