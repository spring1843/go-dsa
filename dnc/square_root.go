package dnc

// SquareRoot solves the problem in O(Log n) time and O(1) space.
func SquareRoot(number, precision int) float64 {
	if number < 0 {
		return -1
	}
	if number == 0 {
		return 0
	}

	start := 0
	end := number
	answer := 1.0

	for start <= end {
		mid := start + (end-start)/2
		if mid == 0 {
			start = mid + 1
			continue
		}
		if mid == number/mid {
			answer = float64(mid)
			break
		}

		if mid < number/mid {
			start = mid + 1
			answer = float64(mid)
		} else {
			end = mid - 1
		}
	}

	increment := 0.1
	for range precision {
		for answer*answer <= float64(number) {
			if answer+increment == answer {
				return answer
			}
			answer += increment
		}
		answer -= increment
		increment /= 10
	}
	return answer
}
