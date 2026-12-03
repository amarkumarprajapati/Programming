package graphs

// Distances returns shortest unweighted distances, using -1 for unreachable vertices.
// Vertices are numbered from 0 to len(graph)-1. An invalid start leaves all distances at -1.
func Distances(graph [][]int, start int) []int {
	distances := make([]int, len(graph))
	for i := range distances {
		distances[i] = -1
	}
	if start < 0 || start >= len(graph) {
		return distances
	}
	distances[start] = 0
	queue := []int{start}
	for head := 0; head < len(queue); head++ {
		vertex := queue[head]
		for _, neighbor := range graph[vertex] {
			if distances[neighbor] == -1 {
				distances[neighbor] = distances[vertex] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return distances
}

// UnionFind tracks components whose members are valid zero-based indices.
type UnionFind struct {
	parent []int
	size   []int
}

func NewUnionFind(count int) *UnionFind {
	sets := &UnionFind{parent: make([]int, count), size: make([]int, count)}
	for i := range sets.parent {
		sets.parent[i] = i
		sets.size[i] = 1
	}
	return sets
}

func (sets *UnionFind) Find(index int) int {
	for index != sets.parent[index] {
		sets.parent[index] = sets.parent[sets.parent[index]]
		index = sets.parent[index]
	}
	return index
}

// Union returns true if it merges two previously separate components.
func (sets *UnionFind) Union(first, second int) bool {
	first, second = sets.Find(first), sets.Find(second)
	if first == second {
		return false
	}
	if sets.size[first] < sets.size[second] {
		first, second = second, first
	}
	sets.parent[second] = first
	sets.size[first] += sets.size[second]
	return true
}

// TopologicalOrder returns a valid ordering for a DAG with zero-based vertices.
// A false result indicates a directed cycle.
func TopologicalOrder(graph [][]int) ([]int, bool) {
	indegree := make([]int, len(graph))
	for _, neighbors := range graph {
		for _, neighbor := range neighbors {
			indegree[neighbor]++
		}
	}

	order := make([]int, 0, len(graph))
	for vertex, degree := range indegree {
		if degree == 0 {
			order = append(order, vertex)
		}
	}
	for head := 0; head < len(order); head++ {
		for _, neighbor := range graph[order[head]] {
			indegree[neighbor]--
			if indegree[neighbor] == 0 {
				order = append(order, neighbor)
			}
		}
	}
	if len(order) != len(graph) {
		return nil, false
	}
	return order, true
}
