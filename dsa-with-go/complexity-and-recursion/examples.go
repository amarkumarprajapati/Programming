package complexity

// SumIterative takes linear time and constant extra space.
func SumIterative(values []int) int {
	sum := 0
	for _, value := range values {
		sum += value
	}
	return sum
}

// SumRecursive takes linear time and logarithmic stack space.
func SumRecursive(values []int) int {
	if len(values) == 0 {
		return 0
	}
	if len(values) == 1 {
		return values[0]
	}
	middle := len(values) / 2
	return SumRecursive(values[:middle]) + SumRecursive(values[middle:])
}
