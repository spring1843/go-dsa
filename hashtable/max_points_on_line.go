package hashtable

// MaxPointsOnALine runs in O(n^2) time and O(n) space.
func MaxPointsOnALine(points [][]int) int {
	if len(points) <= 2 {
		return len(points)
	}

	maxPoints := 1
	for i, point := range points {
		samePoint := 0
		localMax := 0
		slopeCount := make(map[[2]int]int)
		for j := i + 1; j < len(points); j++ {
			if isSame(point, points[j]) {
				samePoint++
				continue
			}
			slope := calculateSlope(point, points[j])
			slopeCount[slope]++
			localMax = max(localMax, slopeCount[slope])
		}
		maxPoints = max(maxPoints, localMax+samePoint+1)
	}
	return maxPoints
}

func isSame(a, b []int) bool {
	return a[0] == b[0] && a[1] == b[1]
}

func calculateSlope(a, b []int) [2]int {
	dy, dx := b[1]-a[1], b[0]-a[0]
	if dx < 0 || (dx == 0 && dy < 0) {
		dy, dx = -dy, -dx
	}
	divisor := gcd(abs(dy), dx)
	return [2]int{dy / divisor, dx / divisor}
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
