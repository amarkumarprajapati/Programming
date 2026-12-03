# 05. Linked lists

A singly linked node points to its successor. A doubly linked list also tracks predecessors, which allows O(1) removal when you already have the node. Finding a node by position still takes O(n). A dummy head simplifies insertion and deletion at the start.

When reversing a singly linked list, save the successor before changing the current node's next pointer. For cycle detection, move one pointer one step and another pointer two steps. If they meet, move one to the head and advance both one step until they meet at the cycle entry.

**Practice.** Reverse a list, merge two sorted lists, remove the nth node from the end, and find the entry to a cycle. Test nil, one node, head deletion, and a self-loop.

## Work through the example

1. Draw the links in `1 → 2 → 3`. Save the next pointer before reversing each link, then verify the old head points to nil.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../06-stacks-queues-and-deques/README.md)
