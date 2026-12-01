package ranges

import (
	"testing"
)

func TestFenwickAgainstDirectSums(t *testing.T) {
	values := []int64{4, -2, 3, 0, 5}
	tree := NewFenwick(len(values))
	for index, value := range values {
		tree.Add(index, value)
	}
	tree.Add(1, -3)
	values[1] -= 3

	for start := 0; start <= len(values); start++ {
		var want int64
		for end := start; end <= len(values); end++ {
			if got := tree.Range(start, end); got != want {
				t.Errorf("Range(%d, %d) = %d, want %d", start, end, got, want)
			}
			if end < len(values) {
				want += values[end]
			}
		}
	}
}
