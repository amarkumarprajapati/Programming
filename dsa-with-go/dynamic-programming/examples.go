package dp

// LongestCommonSubsequence returns the LCS length in Unicode code points.
func LongestCommonSubsequence(first, second string) int {
	columns := []rune(second)
	row := make([]int, len(columns)+1)
	for _, left := range first {
		diagonal := 0
		for column, right := range columns {
			above := row[column+1]
			if left == right {
				row[column+1] = diagonal + 1
			} else {
				row[column+1] = max(above, row[column])
			}
			diagonal = above
		}
	}
	return row[len(columns)]
}
