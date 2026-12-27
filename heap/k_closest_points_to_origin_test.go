package heap

import (
	"slices"
	"testing"
)

/*
TestKClosestPointToOrigin tests solution(s) with the following signature and problem description:

	func KClosestPointToOrigin(points [][]int, k int) [][]int

Given coordinations of points point on an x,y axis and a positive integer k that is smaller than
the number of points, return k closest points to the origin.

For example given {1,1}, {2,2}, {3,3}, {4,4} and k=2, return {1,1}, {2,2}.
*/
func TestKClosestPointToOrigin(t *testing.T) {
	tests := []struct {
		points     [][]int
		k          int
		kthClosest [][]int
	}{
		{[][]int{{}}, 1, [][]int{{}}},
		{[][]int{{10, 10}}, 1, [][]int{{10, 10}}},
		{[][]int{{10, 10}, {-10, -10}, {11, 11}, {12, 12}}, 1, [][]int{{10, 10}}},
		{[][]int{{10, 10}, {-10, -10}, {11, 11}, {12, 12}}, 2, [][]int{{10, 10}, {-10, -10}}},
		{[][]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}, 2, [][]int{{1, 0}, {0, 1}}},
		{[][]int{{2, 0}, {0, 2}, {3, 0}, {1, 0}, {4, 0}}, 2, [][]int{{1, 0}, {2, 0}}},
		{[][]int{{35, 11}, {14, -12}, {50, 100}, {2, 19}, {-17, -18}, {1, 1}, {27, 22}}, 1, [][]int{{1, 1}}},
	}

	for i, test := range tests {
		got := KClosestPointToOrigin(test.points, test.k)
		if !slices.EqualFunc(got, test.kthClosest, slices.Equal) {
			t.Fatalf("Failed test case #%d. Want %d got %d", i, test.kthClosest, got)
		}
	}
}
