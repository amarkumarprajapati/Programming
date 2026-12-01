# 10. Weighted graphs and spanning trees

Use Dijkstra for nonnegative weights. Store tentative distances in a min-heap and skip popped entries that no longer match the best known distance. With a binary heap and duplicate entries, the time bound is O((V+E) log(V+E)). Use Bellman–Ford for negative edges and detect reachable negative cycles with an additional relaxation pass. Floyd–Warshall computes all-pairs distances in O(V³) time.

For a minimum spanning tree of a connected undirected graph, Kruskal sorts edges and joins components with union-find. Prim expands a tree using the cheapest edge crossing its boundary. A disconnected graph produces a spanning forest. Decide how to represent unreachable distances and guard additions to infinity sentinels.

**Practice.** Implement network delay, cheapest path with a stop limit using one relaxation layer per edge count, and Kruskal. Verify a negative-edge case separately from Dijkstra.

## Work through the example

1. Trace Dijkstra on edges `0→1 (8)`, `0→2 (2)`, `2→1 (3)`. Record which heap entry becomes stale.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../11-backtracking-and-greedy/README.md)
