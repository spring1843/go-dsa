package graph

// IsDAG solves the problem in O(V+E) time and O(V) space.
func IsDAG(graph []*Vertex) bool {
	path := make(map[*Vertex]struct{})
	finished := make(map[*Vertex]struct{})
	for _, vertex := range graph {
		if hasCycle(vertex, path, finished) {
			return false
		}
	}
	return true
}

func hasCycle(vertex *Vertex, path, finished map[*Vertex]struct{}) bool {
	if _, ok := path[vertex]; ok {
		return true
	}
	if _, ok := finished[vertex]; ok {
		return false
	}
	path[vertex] = struct{}{}
	for _, neighbor := range vertex.Edges {
		if hasCycle(neighbor, path, finished) {
			return true
		}
	}
	delete(path, vertex)
	finished[vertex] = struct{}{}
	return false
}
