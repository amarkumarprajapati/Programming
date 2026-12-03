# 07. Trees, BSTs, and tries

Use DFS for preorder, inorder, and postorder traversal, and BFS for level order. A recursive traversal takes O(n) time and O(h) stack space for tree height h. An unbalanced BST can have height n, so lookups are only O(log n) when the tree stays balanced.

Validate a BST with inherited lower and upper bounds. Comparing each node only with its children can miss violations deeper in the tree. Decide whether duplicates are allowed and where they are placed. A trie follows one edge per character and marks complete words separately from prefixes. Map-backed children work well for sparse alphabets.

**Practice.** Implement traversal, tree height, BST validation, lowest common ancestor, and trie insert, search, and prefix lookup. Test skewed trees and a word that is also a prefix.

## Work through the example

1. Trace inorder traversal on a balanced tree, then on a skewed tree. Insert a word and a longer word with the same prefix into the trie.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../08-heaps-and-priority-queues/README.md)
