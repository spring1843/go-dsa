package recursion

// Multiply solves the problem in O(Log b) time and O(Log b) space.
func Multiply(a, b int) int {
	if b == 0 {
		return 0
	}
	if b == -1 {
		return -a
	}

	half := Multiply(a, b>>1)
	product := half + half
	if b&1 == 1 {
		product += a
	}
	return product
}
