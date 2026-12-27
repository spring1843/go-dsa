package heap

import (
	"container/heap"
	"math"
)

type (
	point struct {
		coordinates []int
		distance    float64
		index       int
	}
	pointsHeap []point
)

// KClosestPointToOrigin solves the problem in O(n*Log k) time and O(k) space.
func KClosestPointToOrigin(points [][]int, k int) [][]int {
	if len(points) <= 1 {
		return points
	}
	h := make(pointsHeap, 0, k)
	for i, coordinates := range points {
		candidate := newPoint(coordinates, i)
		if len(h) < k {
			heap.Push(&h, candidate)
		} else if len(h) > 0 && h[0].comesAfter(candidate) {
			h[0] = candidate
			heap.Fix(&h, 0)
		}
	}

	output := make([][]int, k)
	for i := k - 1; i >= 0; i-- {
		output[i] = heap.Pop(&h).(point).coordinates
	}
	return output
}

func newPoint(a []int, index int) point {
	return point{
		coordinates: a,
		distance:    math.Sqrt(float64(a[0]*a[0] + a[1]*a[1])),
		index:       index,
	}
}

func (p point) comesAfter(other point) bool {
	if p.distance == other.distance {
		return p.index > other.index
	}
	return p.distance > other.distance
}

func (p pointsHeap) Len() int           { return len(p) }
func (p pointsHeap) Less(i, j int) bool { return p[i].comesAfter(p[j]) }
func (p pointsHeap) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *pointsHeap) Push(x any)        { *p = append(*p, x.(point)) }

func (p *pointsHeap) Pop() any {
	old := *p
	tmp := old[len(old)-1]
	*p = old[0 : len(old)-1]
	return tmp
}
