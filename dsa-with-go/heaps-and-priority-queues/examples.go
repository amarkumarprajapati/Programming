package heaps

import "container/heap"

type minHeap []int

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(value any)    { *h = append(*h, value.(int)) }
func (h *minHeap) Pop() any {
	last := len(*h) - 1
	value := (*h)[last]
	*h = (*h)[:last]
	return value
}

// KthLargest counts duplicate values separately and keeps at most k candidates.
func KthLargest(values []int, k int) (int, bool) {
	if k < 1 || k > len(values) {
		return 0, false
	}
	candidates := minHeap(append([]int(nil), values[:k]...))
	heap.Init(&candidates)
	for _, value := range values[k:] {
		if value > candidates[0] {
			candidates[0] = value
			heap.Fix(&candidates, 0)
		}
	}
	return candidates[0], true
}
