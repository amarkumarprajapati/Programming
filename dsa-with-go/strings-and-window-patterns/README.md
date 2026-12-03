# 03. Strings, two pointers, and sliding windows

Indexing a Go string gives bytes. Use []rune if a problem specifies Unicode code points, and state which representation your indices refer to. For palindrome checks, move pointers inward. For a target pair in a sorted slice, move the left pointer after a sum that's too small and the right pointer after a sum that's too large.

For a sliding window, define the property that the current window must maintain. For longest substring without repeats, track the latest position of each character and only move the left boundary forward. For shortest valid windows, shrink while the condition holds and record the best valid window before shrinking.

**Practice.** Solve valid palindrome, three sum, longest unique substring, permutation in string, and minimum window substring. Compare a Unicode input with its byte-oriented interpretation.

## Work through the example

1. Trace `é🙂éa` and mark when the left pointer advances. Explain why it never moves backward.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../04-sorting-and-binary-search/README.md)
