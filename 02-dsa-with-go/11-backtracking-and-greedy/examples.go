package backtracking

import (
	"cmp"
	"slices"
)

// Subsets returns all subsets by index. Equal input values can yield equal subsets.
func Subsets(values []int) [][]int {
	var result [][]int
	path := make([]int, 0, len(values))
	var visit func(int)
	visit = func(start int) {
		result = append(result, slices.Clone(path))
		for index := start; index < len(values); index++ {
			path = append(path, values[index])
			visit(index + 1)
			path = path[:len(path)-1]
		}
	}
	visit(0)
	return result
}

// Interval represents a half-open interval with Start < End.
type Interval struct {
	Start, End int
}

// MaxNonOverlapping returns a maximum-size schedule without changing the input.
func MaxNonOverlapping(intervals []Interval) []Interval {
	ordered := slices.Clone(intervals)
	slices.SortFunc(ordered, func(a, b Interval) int {
		return cmp.Compare(a.End, b.End)
	})

	selected := make([]Interval, 0, len(ordered))
	for _, interval := range ordered {
		if len(selected) == 0 || interval.Start >= selected[len(selected)-1].End {
			selected = append(selected, interval)
		}
	}
	return selected
}
