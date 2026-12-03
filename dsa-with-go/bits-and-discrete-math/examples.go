package bits

// GCD returns the greatest common divisor, with GCD(0, 0) defined as 0.
func GCD(first, second uint64) uint64 {
	for second != 0 {
		first, second = second, first%second
	}
	return first
}

// CountSetBits counts the one bits by clearing the lowest remaining bit each time.
func CountSetBits(value uint64) int {
	count := 0
	for value != 0 {
		value &= value - 1
		count++
	}
	return count
}
