package dp

import "testing"

/*
TestRodCutting tests solution(s) with the following signature and problem description:

	CutRod(prices []int, n int) int

Given a list of prices where the price at index i is for a rod of length i+1, and a
non-negative number n that is not larger than the length of the price table, indicating the
length of a given rod, calculate maximum revenue that can be earned by cutting the rod and
selling the pieces when cutting is free.

For example given {1,5,8,9,10} and 3, return 8 because a 1 inch rod is $1, a 2 inch rod is $5,
a 3 inch rod is $8, and a rod of length 3 can be sold in these ways:

	1 + 1 + 1 inches earns 1 + 1 + 1 = 3
	1 + 2 inches earns 1 + 5 = 6
	3 inches (no cuts) earns 8, which is the maximum
*/
func TestRodCutting(t *testing.T) {
	tests := []struct {
		snacks   []int
		n        int
		solution int
	}{
		{[]int{1}, 0, 0},
		{[]int{1}, 1, 1},
		{[]int{1, 2}, 2, 2},
		{[]int{1, 3, 5, 10, 15}, 2, 3},
		{[]int{1, 3, 5, 10, 15}, 3, 5},
		{[]int{1, 5, 8, 9, 10}, 3, 8},
		{[]int{1, 5, 8, 9, 10}, 4, 10},
		{[]int{1, 5, 8, 9, 10, 20, 30}, 4, 10},
	}

	for i, test := range tests {
		if got := CutRod(test.snacks, test.n); got != test.solution {
			t.Fatalf("Failed test case #%d. Want %#v got %#v", i, test.solution, got)
		}
	}
}
