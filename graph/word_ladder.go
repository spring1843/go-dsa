package graph

import "container/list"

type vertex struct {
	word     string
	edges    []*vertex
	distance int
}

var graph = make(map[string]*vertex)

// WordLadder solves the problem in O(n^2*k) time and O(n*k) space, where n is the number of words and k is the number of letters in each word.
func WordLadder(start, end string, dic []string) int {
	graph = make(map[string]*vertex)

	graph[start] = &vertex{word: start, edges: nil, distance: 0}
	for _, w := range dic {
		graph[w] = &vertex{word: w, edges: nil, distance: 0}
	}

	for w1 := range graph {
		for _, w2 := range dic {
			if isDifferentByOneLetter(w1, w2) {
				graph[w1].edges = append(graph[w1].edges, graph[w2])
			}
		}
	}
	return bfsMinTransformation(start, end)
}

func bfsMinTransformation(beginWord, endWord string) int {
	shortest := 0
	source := graph[beginWord]
	seen := make(map[*vertex]struct{})
	queue := list.New()

	queue.PushBack(source)
	for queue.Len() != 0 {
		tmp := queue.Remove(queue.Front()).(*vertex)
		for _, v := range tmp.edges {
			if _, ok := seen[v]; ok {
				continue
			}
			v.distance = tmp.distance + 1
			seen[v] = struct{}{}
			if v.word == endWord && (v.distance < shortest || shortest == 0) {
				shortest = v.distance
			}
			queue.PushBack(v)
		}
	}
	return shortest
}

func isDifferentByOneLetter(a, b string) bool {
	oneDiff := false
	for i := range a {
		if a[i] != b[i] {
			if oneDiff {
				return false
			}
			oneDiff = true
		}
	}
	return oneDiff
}
