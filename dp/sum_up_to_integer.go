package dp

// SumUpToInteger solves the problem in O(n*sum) time and O(sum) space.
func SumUpToInteger(numbers []int, sum int) bool {
	dp := make([]bool, sum+1)
	dp[0] = true

	for _, number := range numbers {
		for j := sum; j >= number; j-- {
			dp[j] = dp[j] || dp[j-number]
		}
	}

	return dp[sum]
}
