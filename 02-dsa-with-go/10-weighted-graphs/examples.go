package weightedgraphs

import (
	"container/heap"
	"math"
)

// Edge connects to a valid zero-based vertex with a nonnegative weight.
type Edge struct {
	To     int
	Weight int64
}

type candidate struct {
	vertex   int
	distance int64
}

type queue []candidate

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].distance < q[j].distance }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(value any)    { *q = append(*q, value.(candidate)) }
func (q *queue) Pop() any {
	last := len(*q) - 1
	value := (*q)[last]
	*q = (*q)[:last]
	return value
}

// Dijkstra returns shortest distances for a graph with nonnegative edge weights.
// Unreachable vertices and distances exceeding MaxInt64 are reported as -1.
// An invalid start leaves all distances at -1.
func Dijkstra(graph [][]Edge, start int) []int64 {
	distances := make([]int64, len(graph))
	for vertex := range distances {
		distances[vertex] = -1
	}
	if start < 0 || start >= len(graph) {
		return distances
	}

	distances[start] = 0
	pending := queue{{vertex: start, distance: 0}}
	for pending.Len() > 0 {
		current := heap.Pop(&pending).(candidate)
		if current.distance != distances[current.vertex] {
			continue
		}
		for _, edge := range graph[current.vertex] {
			if edge.Weight > math.MaxInt64-current.distance {
				continue
			}
			next := current.distance + edge.Weight
			if distances[edge.To] < 0 || next < distances[edge.To] {
				distances[edge.To] = next
				heap.Push(&pending, candidate{vertex: edge.To, distance: next})
			}
		}
	}
	return distances
}
