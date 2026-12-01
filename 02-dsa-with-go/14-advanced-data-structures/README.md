# 14. Range queries and advanced algorithms

A Fenwick tree supports point updates and prefix sums in O(log n). Use one-based indices and i & -i as the step. A segment tree supports associative range queries and point updates in O(log n). Lazy propagation is useful when updates cover ranges. For immutable idempotent operations such as minimum, a sparse table supports O(1) queries after O(n log n) preprocessing.

Use KMP for linear-time substring search when repeated prefixes would cause rescanning. Familiarize yourself with strongly connected components, binary lifting for tree ancestors, and max flow after mastering basic graphs. For offline connectivity or range problems, decide whether sorting queries lets you avoid a more complex online structure.

**Practice.** Implement Fenwick sums and a segment tree for range minima. Compare both with a brute-force implementation on short randomized sequences. Implement KMP and compare its first-match result with strings.Index.

## Work through the example

1. Build prefix sums for `[4, -2, 3]`, then update index 1 and compare Fenwick results against direct sums.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md)
