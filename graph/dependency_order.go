package graph

import "slices"

// DependencyOrder solves the problem in O(V+E) time and O(V) space.
func DependencyOrder(graph []*VertexWithIngress) ([]*VertexWithIngress, error) {
	sorted, err := TopologicalSort(graph)
	if err != nil {
		return nil, err
	}
	slices.Reverse(sorted)
	return sorted, nil
}
