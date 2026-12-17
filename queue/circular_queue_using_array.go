package queue

import (
	"math"
	"slices"
)

const emptyValue = math.MinInt64

// CircularQueue is a fixed size queue that overwrites its oldest element when it is full.
type CircularQueue struct {
	data []int
	size int
	head int
	tail int
}

// NewCircularQueue returns an empty circular queue with the given size.
func NewCircularQueue(size int) *CircularQueue {
	size = max(size, 0)
	return &CircularQueue{
		data: slices.Repeat([]int{emptyValue}, size),
		size: size,
		head: -1,
		tail: 0,
	}
}

func (queue *CircularQueue) enqueue(n int) {
	if queue.size == 0 {
		return
	}
	queue.head = queue.nextCircularSlicePosition(queue.head)

	if queue.data[queue.head] != emptyValue {
		queue.tail = queue.nextCircularSlicePosition(queue.tail)
	}

	queue.data[queue.head] = n
}

func (queue *CircularQueue) dequeue() (int, error) {
	if queue.size == 0 || queue.data[queue.tail] == emptyValue {
		return 0, ErrQueueEmpty
	}

	output := queue.data[queue.tail]
	queue.data[queue.tail] = emptyValue
	queue.tail = queue.nextCircularSlicePosition(queue.tail)
	return output, nil
}

func (queue *CircularQueue) nextCircularSlicePosition(value int) int {
	value++
	if value == queue.size {
		return 0
	}
	return value
}
