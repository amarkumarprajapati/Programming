# Data structures and algorithms with Go

Start with the [Go fundamentals](../01-language-fundamentals/go/README.md). Work through the topics in order, then revisit earlier problems under time or memory constraints. For each solution, write down its invariant, time and space complexity, and the inputs most likely to break it.

1. [Complexity and recursion](01-complexity-and-recursion/README.md)
2. [Arrays, slices, maps, and prefix sums](02-arrays-and-hashing/README.md)
3. [Strings, two pointers, and sliding windows](03-strings-and-window-patterns/README.md)
4. [Sorting and binary search](04-sorting-and-binary-search/README.md)
5. [Linked lists](05-linked-lists/README.md)
6. [Stacks, queues, and deques](06-stacks-queues-and-deques/README.md)
7. [Trees, BSTs, and tries](07-trees-bsts-and-tries/README.md)
8. [Heaps and priority queues](08-heaps-and-priority-queues/README.md)
9. [Graphs, BFS, DFS, and union-find](09-graphs-and-union-find/README.md)
10. [Weighted graphs and spanning trees](10-weighted-graphs/README.md)
11. [Backtracking, greedy algorithms, and intervals](11-backtracking-and-greedy/README.md)
12. [Dynamic programming](12-dynamic-programming/README.md)
13. [Bit operations and discrete math](13-bits-and-discrete-math/README.md)
14. [Range queries and advanced algorithms](14-advanced-data-structures/README.md)

## How to work through a topic

1. Read the lesson and predict the result of its worked example by hand.
2. Open its examples.go file and compare the implementation with your trace. Explain the invariant and time and space complexity.
3. Run the topic's tests. Read examples_test.go, add an edge case, and rerun the tests.
4. Solve a practice problem from the lesson in a fresh Go file, then explain when the approach fails or needs a different data structure.

Study chapters 01–06 for fundamentals and common patterns, 07–10 for trees and graphs, and 11–14 for problem-solving techniques and advanced structures. Start at 01 and follow the numbered folders.

From the repository root, run one chapter or the full suite.

```powershell
Set-Location 02-dsa-with-go
go test -v ./01-complexity-and-recursion
go test ./...
```


## Earlier notes

The original [basics](reference/01-basics/) and [array notes](reference/02-arrays/) are available for review.
