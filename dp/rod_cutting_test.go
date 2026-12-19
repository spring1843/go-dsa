package dp

import "testing"

/*
TestRodCutting tests solution(s) with the following signature and problem description:

	CutRod(prices []int, n int) int

Given a rod of length n and a price table, return the maximum revenue from
cutting the rod and selling the pieces. Cutting is free. The length n is
nonnegative, and the table must have a price for each length from 1 to n.

For example given prices {1,5,8,9,10} and n = 4, return 10 by selling two
2-inch pieces for 5 each.
*/
func TestRodCutting(t *testing.T) {
	tests := []struct {
		snacks   []int
		n        int
		solution int
	}{
		{nil, 0, 0},
		{[]int{1}, 1, 1},
		{[]int{1, 2}, 2, 2},
		{[]int{1, 3, 5, 10, 15}, 2, 3},
		{[]int{1, 3, 5, 10, 15}, 3, 5},
		{[]int{1, 5, 8, 9, 10}, 4, 10},
		{[]int{1, 5, 8, 9, 10, 20, 30}, 4, 10},
	}

	for i, test := range tests {
		if got := CutRod(test.snacks, test.n); got != test.solution {
			t.Fatalf("Failed test case #%d. Want %#v got %#v", i, test.solution, got)
		}
	}
}
