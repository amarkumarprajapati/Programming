# 02. Arrays, slices, maps, and prefix sums

Use a slice for ordered values, a map for key lookups, and a map of empty structs for membership. For two sum, check whether the complement exists before storing the current index. This prevents using the same element twice. Hash lookup is expected O(1), so the complete scan takes expected O(n) time and O(n) space.

Build a prefix sum with one extra slot initialized to zero. The sum over [left, right) is prefix[right] − prefix[left]. For counting subarrays that sum to a target, seed the prefix frequency map with one occurrence of zero, then look up prefix − target before recording the current prefix. This handles negative values.

**Practice.** Solve two sum, group anagrams, product except self, and subarray sum equals k. Check duplicates, all-zero inputs, and empty ranges.

## Work through the example

1. Trace `[1, -1, 1]` with target `1`. Write down each prefix sum and its frequency before processing the next value.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../03-strings-and-window-patterns/README.md)
