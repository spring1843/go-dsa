package graph

import (
	"math"
	"slices"
)

// CheapestFlights solves the problem in O(k*(V+E)) time and O(V) space, where k is the number of flights allowed.
func CheapestFlights(flights [][]int, cityCount, source, destination, maxStops int) int {
	cheapest := make([]int, cityCount)
	for city := range cheapest {
		cheapest[city] = math.MaxInt64
	}
	cheapest[source] = 0

	for range maxStops + 1 {
		previous := slices.Clone(cheapest)
		for _, flight := range flights {
			from, to, price := flight[0], flight[1], flight[2]
			if previous[from] != math.MaxInt64 {
				cheapest[to] = min(cheapest[to], previous[from]+price)
			}
		}
		if slices.Equal(previous, cheapest) {
			break
		}
	}

	if cheapest[destination] == math.MaxInt64 {
		return -1
	}
	return cheapest[destination]
}
