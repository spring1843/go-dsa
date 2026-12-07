package bit

import (
	"errors"
	"math"
	"testing"
)

/*
TestDivision tests solution(s) with the following signature and problem description:

	func Divide(x, y int) (int, error)

Given two integers, divide them without using the built-in `/` or `*` operators.
Round the quotient toward zero similar to how Go's / operator works between two integers.

For example given 20 and 4 return 5 and given -7 and 2 return -3.
*/
func TestDivision(t *testing.T) {
	tests := []struct {
		a, b        int
		expectedErr error
	}{
		{0, 1, nil},
		{10, 0, ErrDivisionByZero},
		{20, 2, nil},
		{20, 4, nil},
		{20, 3, nil},
		{10, -2, nil},
		{-10, 2, nil},
		{-10, -2, nil},
		{-7, 2, nil},
		{7, -2, nil},
		{7, math.MinInt, nil},
		{1 << 40, 1 << 35, nil},
		{math.MaxInt, 1, nil},
		{math.MinInt, 1, nil},
		{math.MinInt, -1, nil},
		{math.MinInt, math.MinInt, nil},
	}

	for i, test := range tests {
		got, err := Divide(test.a, test.b)
		if !errors.Is(err, test.expectedErr) {
			t.Fatalf("Failed test case #%d. Want error %v got %v", i, test.expectedErr, err)
		}
		if test.expectedErr != nil {
			continue
		}
		if want := test.a / test.b; got != want {
			t.Fatalf("Failed test case #%d. Want %#v got %#v", i, want, got)
		}
	}
}
