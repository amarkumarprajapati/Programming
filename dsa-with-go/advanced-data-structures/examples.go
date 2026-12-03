package ranges

// Fenwick supports zero-based point updates and half-open range sums.
type Fenwick struct {
	tree []int64
}

func NewFenwick(length int) *Fenwick {
	return &Fenwick{tree: make([]int64, length+1)}
}

func (f *Fenwick) Add(index int, delta int64) {
	if index < 0 || index >= len(f.tree)-1 {
		panic("Fenwick index out of range")
	}
	for position := index + 1; position < len(f.tree); position += position & -position {
		f.tree[position] += delta
	}
}

func (f *Fenwick) Prefix(end int) int64 {
	if end < 0 || end >= len(f.tree) {
		panic("Fenwick prefix out of range")
	}
	var sum int64
	for end > 0 {
		sum += f.tree[end]
		end -= end & -end
	}
	return sum
}

func (f *Fenwick) Range(start, end int) int64 {
	if start > end {
		panic("Fenwick range start exceeds end")
	}
	return f.Prefix(end) - f.Prefix(start)
}
