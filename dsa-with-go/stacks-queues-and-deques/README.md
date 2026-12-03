# 06. Stacks, queues, and deques

Use append and pop from the end of a slice for a stack. For a short-lived BFS queue, advance a head index. For a long-lived queue, use a circular buffer or periodically compact storage. Zero removed pointer slots if the buffer survives and would otherwise retain the pointed-to objects.

A monotonic stack removes elements that are no longer useful candidates. For daily temperatures, store indices with unresolved next-warmer days and pop them when a warmer reading arrives. In a sliding-window maximum, keep candidate indices in a decreasing deque and discard expired indices from the front. Each index enters and leaves at most once, giving O(n) time.

**Practice.** Solve valid parentheses, implement a queue with two stacks, and solve daily temperatures and sliding-window maximum. Specify how equal values are handled.

## Work through the example

1. Trace `[73, 73, 71, 74]` and track indices in the stack. Explain why equal readings stay on the stack.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../07-trees-bsts-and-tries/README.md)
