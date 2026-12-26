package graph

import (
	"math"
	"testing"
)

/*
TestCheapestFlights tests solution(s) with the following signature and problem description:

	func CheapestFlights(flights [][]int, cityCount, source, destination, maxStops int) int

Given a list of flights each with a source and destination and a price, a maximum number of stops,
source, and destination cities, return the cheapest costs not exceeding the maximum number of stops
to reach from source city to destination.

Cities are numbered from 0 to number of cities -1, inclusive.

For example given flights {{0,1,100},{1,2,100},{0,2,500}}, 3 cities, source 0, destination 2, and
at most 1 stop, return 200 because:

	0 -> 1 -> 2 costs 100 + 100 = 200 with one stop at city 1
	0 -> 2 costs 500 with no stops

With at most 0 stops only the direct flight is allowed, so the answer would be 500.
*/
func TestCheapestFlights(t *testing.T) {
	tests := []struct {
		flight                                                 [][]int
		cityCount, source, destination, maxStops, cheapestCost int
	}{
		{[][]int{{0, 1, math.MaxInt64}}, 3, 0, 2, 2, -1},
		{[][]int{{0, 1, 10}, {1, 2, 10}, {0, 2, 5}}, 3, 0, 2, 2, 5},
		{[][]int{{0, 1, 10}, {1, 2, 10}, {0, 2, 5}}, 3, 0, 2, 2, 5},
		{[][]int{{0, 1, 10}, {1, 2, 10}, {0, 2, 10}}, 3, 0, 2, 2, 10},
		{[][]int{{0, 1, 10}, {1, 2, 10}, {0, 2, 20}}, 3, 0, 2, 1, 20},
		{[][]int{{0, 1, 10}, {1, 2, 10}, {0, 2, 20}}, 3, 0, 2, 1, 20},
		{[][]int{{0, 1, 100}}, 2, 0, 1, 0, 100},
		{[][]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}}, 3, 0, 2, 1, 200},
		{[][]int{{0, 1, 100}, {1, 2, 100}}, 3, 0, 2, 0, -1},
		{[][]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}}, 3, 0, 2, 0, 500},
		{layeredFlights(40), 82, 0, 81, 40, 41},
		{[][]int{{0, 1, 1}, {1, 0, 1}}, 3, 0, 2, math.MaxInt - 1, -1},
	}

	for i, test := range tests {
		got := CheapestFlights(test.flight, test.cityCount, test.source, test.destination, test.maxStops)
		if got != test.cheapestCost {
			t.Fatalf("Failed test case #%d. Want %d got %d", i, test.cheapestCost, got)
		}
	}
}

// layeredFlights returns flights through the given number of layers of two cities each.
// Every city has a flight to both cities of the next layer, and the last two cities have one to the
// destination, so there are 2^layers routes.
func layeredFlights(layers int) [][]int {
	flights := [][]int{{0, 1, 1}, {0, 2, 1}}
	for city := 1; city < 2*layers-1; city += 2 {
		for _, from := range []int{city, city + 1} {
			flights = append(flights, []int{from, city + 2, 1}, []int{from, city + 3, 1})
		}
	}
	destination := 2*layers + 1
	return append(flights, []int{destination - 2, destination, 1}, []int{destination - 1, destination, 1})
}
