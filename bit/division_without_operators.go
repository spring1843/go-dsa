package bit

import "errors"

// ErrDivisionByZero occurs when the divisor is zero.
var ErrDivisionByZero = errors.New("division by zero")

// Divide solves the problem in O(1) time and O(1) space.
func Divide(x, y int) (int, error) {
	if y == 0 {
		return 0, ErrDivisionByZero
	}
	negative := (x < 0) != (y < 0)
	if x < 0 {
		x = -x
	}
	if y < 0 {
		y = -y
	}

	quotient := 0
	power := uint64(32)
	yPower := y << power
	reminder := x

	for reminder >= y {
		for yPower > reminder {
			yPower >>= 1
			power--
		}
		quotient += 1 << power
		reminder -= yPower
	}
	if negative {
		return -quotient, nil
	}
	return quotient, nil
}
