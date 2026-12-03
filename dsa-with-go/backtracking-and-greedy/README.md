# 11. Backtracking, greedy algorithms, and intervals

Backtracking chooses a candidate, explores it recursively, and undoes the choice. When storing a result built from a mutable slice, copy it. To avoid duplicate combinations, sort candidates and skip equal values at the same recursion depth. Explain the size of the search space and any pruning assumptions.

A greedy choice needs a correctness argument. For maximum nonoverlapping intervals, choosing the earliest finish keeps as much room as possible for later choices. An exchange argument shows that an optimal schedule can start with that interval. Define whether touching endpoints overlap before implementing interval logic.

**Practice.** Generate subsets, permutations with duplicates, and combination sums. Solve interval merging, activity selection, and jump game. Find a coin system where greedy change fails.

## Work through the example

1. Draw the subset recursion tree for `[1, 2]`. Record where choices are undone. For intervals, trace why the earliest finish leaves room for later choices.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../12-dynamic-programming/README.md)
