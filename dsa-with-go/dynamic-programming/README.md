# 12. Dynamic programming

Define the state, transition, base cases, evaluation order, and final answer before coding. Memoization evaluates only reachable states. Tabulation makes dependencies and space reuse explicit. Estimate time as the number of states multiplied by the work per state.

In 0/1 knapsack, visit capacities in decreasing order so the current item cannot be reused. In unbounded knapsack, increasing order permits reuse. For longest common subsequence, use two prefix lengths as the state. Compress to two rows when you only need the length. Keep reconstruction information when you need the chosen sequence.

**Practice.** Solve climbing stairs, house robber, coin change, knapsack, longest increasing subsequence, longest common subsequence, and edit distance. Then try grid, interval, tree, and bitmask DP. Compare a small DP result against exhaustive search.

## Work through the example

1. Fill the LCS table for `abc` and `ac`, then trace the same states in one row and identify where the previous diagonal is saved.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../13-bits-and-discrete-math/README.md)
