# 01. Complexity and recursion

Use Big O to describe growth as input size increases. Count the work across all loop iterations. For example, a triangular nested loop performs n(n−1)/2 comparisons, which is O(n²). A loop that halves its remaining range takes O(log n). Include call frames when measuring extra space.

A recursive function needs a base case and a step that moves toward it. Trace both the calls and the returned results. A linear recursive sum takes O(n) time and O(n) stack space. An iterative version takes O(1) extra space.

**Practice.** Implement iterative and recursive sums. Trace a divide-and-conquer sum on odd and even input lengths. Explain why the divide-and-conquer version still visits O(n) elements but uses O(log n) stack space.

## Work through the example

1. Trace `[2, 3, 5]` as the input is split into halves. Compare the number of additions and the stack depth with the loop version.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../02-arrays-and-hashing/README.md)
