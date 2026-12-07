package bit

import (
	"errors"
	"math"
)

// ErrDivisionByZero occurs when the divisor is zero.
var ErrDivisionByZero = errors.New("division by zero")

// Divide solves the problem in O(1) time and O(1) space.
func Divide(x, y int) (int, error) {
	if y == 0 {
		return 0, ErrDivisionByZero
	}
	negative := (x < 0) != (y < 0)
	reminder, divisor := min(x, -x), min(y, -y)

	quotient := 0
	for power := 63; power >= 0; power-- {
		if divisor >= math.MinInt>>power && reminder <= divisor<<power {
			reminder -= divisor << power
			quotient += -1 << power
		}
	}
	if negative {
		return quotient, nil
	}
	return -quotient, nil
}
