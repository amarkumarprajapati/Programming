# 04. Sorting and binary search

Compare insertion sort, merge sort, and quicksort by time, extra memory, and stability. Insertion sort is O(n²) in the worst case. Merge sort is O(n log n) and stable if ties come from the left half first. Quicksort pivots partition the input and can degenerate to O(n²). In practical Go code, use slices.Sort for ordered values or slices.SortStableFunc when ties must retain their order.

Binary search can find the first position where a monotone predicate changes from false to true. Keep a half-open search range [lo, hi), use lo + (hi-lo)/2, and return lo when the range is empty. A result at len(values) means the predicate never held.

**Practice.** Implement merge sort, lower bound, search in a rotated sorted array, and binary search on the minimum feasible capacity. Verify all-equal slices and targets outside the input range.

## Work through the example

1. Trace lower bound for `2` in `[1, 2, 2, 4]`, then merge the sorted halves `[1, 4]` and `[2, 2]`.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../05-linked-lists/README.md)
