# 13. Bit operations and discrete math

Use unsigned integers when manipulating raw bits. Check bit i with a mask, set it with OR, and clear it with Go's &^ operator. The expression x & (x-1) clears the lowest set bit for a positive integer. Use math/bits for population count and bit-length operations. XOR cancels matching pairs.

Learn Euclid's GCD, a sieve for primes, modular arithmetic, and binary exponentiation. Reduce intermediate values modulo m but remember a multiplication can overflow before the reduction. Use an overflow-safe representation when the constraints require one. Count combinations carefully when duplicate values are present.

**Practice.** Solve single number, count set bits, enumerate subsets by mask, implement GCD and prime sieving, and compute modular powers. Check zero, powers of two, and the largest supported inputs.

## Work through the example

1. Trace `GCD(48, 18)` with the modulo operation. For `0b10110`, write the bit pattern after clearing the lowest set bit repeatedly.
2. Read the [Go implementation](examples.go) and compare it with your trace.
3. From this folder, run `go test -v` and read the [tests](examples_test.go). Add an edge case, then solve one practice problem without looking at the example.

[Back to the DSA roadmap](../README.md) | [Next topic](../14-advanced-data-structures/README.md)
