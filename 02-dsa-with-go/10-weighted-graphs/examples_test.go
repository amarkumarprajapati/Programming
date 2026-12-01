package weightedgraphs

import (
	"math"
	"slices"
	"testing"
)

func TestDijkstra(t *testing.T) {
	graph := [][]Edge{
		{{To: 1, Weight: 8}, {To: 2, Weight: 2}, {To: 4, Weight: math.MaxInt64}},
		nil,
		{{To: 1, Weight: 3}},
		nil,
		{{To: 3, Weight: 1}},
	}
	want := []int64{0, 5, 2, -1, math.MaxInt64}
	if got := Dijkstra(graph, 0); !slices.Equal(got, want) {
		t.Fatalf("distances = %v, want %v", got, want)
	}
}
