package recursion

// PowerOf solves the problem in O(Log n) time and O(Log n) space.
func PowerOf(x, n int) int {
	if n < 0 {
		return 1 / PowerOf(x, -n)
	}
	if n == 0 {
		return 1
	}
	if n == 1 {
		return x
	}
	if n%2 == 0 {
		return PowerOf(x*x, n/2)
	}
	return PowerOf(x, n-1) * x
}
