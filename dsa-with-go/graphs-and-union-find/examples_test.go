package graphs

import (
	"slices"
	"testing"
)

func TestDistances(t *testing.T) {
	graph := [][]int{{1, 2}, {2}, {0}, {}}
	if got := Distances(graph, 0); !slices.Equal(got, []int{0, 1, 1, -1}) {
		t.Fatalf("Distances = %v, want [0 1 1 -1]", got)
	}
}

func TestUnionFind(t *testing.T) {
	sets := NewUnionFind(4)
	if !sets.Union(0, 1) || !sets.Union(1, 2) || sets.Union(0, 2) {
		t.Fatal("wrong merge result")
	}
	if sets.Find(0) != sets.Find(2) || sets.Find(0) == sets.Find(3) {
		t.Fatal("wrong components")
	}
}

func TestTopologicalOrder(t *testing.T) {
	order, ok := TopologicalOrder([][]int{{1}, {2}, {}})
	if !ok || !slices.Equal(order, []int{0, 1, 2}) {
		t.Fatalf("order = %v, %t, want [0 1 2], true", order, ok)
	}
	if _, ok := TopologicalOrder([][]int{{1}, {0}}); ok {
		t.Fatal("cycle accepted")
	}
}
