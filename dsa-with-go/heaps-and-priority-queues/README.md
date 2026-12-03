# 08. Heaps and priority queues

A binary min-heap stores its smallest element at the root. In a zero-indexed slice, the children of i are 2i+1 and 2i+2. Insertion and removal cost O(log n), and bottom-up construction costs O(n). Go's container/heap calls your type's Push and Pop methods to update storage. Use heap.Push and heap.Pop for heap operations.

Keep a min-heap of size k for the k largest values seen so far. The root is the smallest retained candidate. For merging k sorted sequences, keep the next value from each nonempty sequence in a heap, along with its source position.

**Practice.** Solve kth largest, top-k frequent values, and merge k sorted lists. Build a streaming median with a max-heap for the lower half and a min-heap for the upper half.

## Work through the example

1. Trace the heap while keeping the three largest values in `[4, 1, 2, 9, 8]`. Compare each value with the heap root.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../09-graphs-and-union-find/README.md)
