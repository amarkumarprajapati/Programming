package windows

// LongestUniqueSubstring measures the best window in Unicode code points.
func LongestUniqueSubstring(text string) int {
	lastSeen := make(map[rune]int)
	left, right, best := 0, 0, 0
	for _, char := range text {
		if previous, exists := lastSeen[char]; exists && previous >= left {
			left = previous + 1
		}
		lastSeen[char] = right
		best = max(best, right-left+1)
		right++
	}
	return best
}
