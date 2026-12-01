# 09. Graphs, BFS, DFS, and union-find

Use an adjacency list for sparse graphs. Add both directions only for undirected edges. Traverse all vertices if the graph may be disconnected. BFS gives shortest distances when edges have equal cost. Mark vertices visited when enqueuing so they only enter once. BFS and DFS take O(V+E) with adjacency lists.

Use topological sorting on a directed acyclic graph. Kahn's algorithm starts with zero-indegree vertices and decrements neighbors when removing a vertex. If fewer than V vertices are processed, a cycle exists. Union-find supports connectivity as undirected edges are added. Use path compression and union by size.

**Practice.** Solve islands, clone graph, connected components, course scheduling, and redundant connection. Include isolated vertices, self-loops, and disconnected graphs.

## Work through the example

1. Draw a graph with a cycle and a disconnected node. Mark vertices as soon as they enter the BFS queue. Then compare BFS with topological ordering on a separate DAG.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../10-weighted-graphs/README.md)
