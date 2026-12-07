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
	reminder, divisor := uint64(x), uint64(y)
	if x < 0 {
		reminder = -reminder
	}
	if y < 0 {
		divisor = -divisor
	}

	var quotient uint64
	for power := 63; power >= 0; power-- {
		if reminder>>power >= divisor {
			reminder -= divisor << power
			quotient |= 1 << power
		}
	}
	if negative {
		quotient = -quotient
	}
	return int(quotient), nil
}
