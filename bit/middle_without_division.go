package bit

// MiddleWithoutDivision solves the problem in O(1) time and O(1) space.
//
// It uses the identity floor((a+b)/2) = (a&b) + ((a^b)>>1), which never forms a+b
// and therefore cannot overflow.
func MiddleWithoutDivision(low, high int) int {
	return AdditionWithoutArithmeticOperators(low&high, (low^high)>>1)
}
