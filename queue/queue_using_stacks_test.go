package queue

import (
	"errors"
	"testing"
)

/*
TestQueueUsingStacks tests solution(s) with the following signature and problem description:

	type UsingStacks struct {
		stack1 Stack
		stack2 Stack
	}
	(usingStacks *UsingStacks) enqueue(n int)
	(usingStacks *UsingStacks) dequeue() (int, error)

Implement a queue of integers using two stacks. The queue should support enqueue and dequeue operations.
*/
func TestQueueUsingStacks(t *testing.T) {
	tests := []struct {
		enqueue                  []int
		dequeueTimes             int
		expectedLastDequeuedItem int
		expectedErr              error
	}{
		{[]int{}, 1, 0, ErrStackEmpty},
		{[]int{1, 2}, 3, 0, ErrStackEmpty},
		{[]int{1, 2, 3, 4}, 1, 1, nil},
		{[]int{1, 2, 3, 4}, 2, 2, nil},
		{[]int{1, 2, 3, 4}, 3, 3, nil},
		{[]int{1, 2, 2, 3}, 2, 2, nil},
	}

	for i, test := range tests {
		queue := new(UsingStacks)
		for _, n := range test.enqueue {
			queue.enqueue(n)
		}

		var n int
		var err error
		for range test.dequeueTimes {
			n, err = queue.dequeue()
			if err != nil {
				break
			}
		}
		if !errors.Is(err, test.expectedErr) {
			t.Fatalf("Failed test case #%d. Want error %v got %v", i, test.expectedErr, err)
		}
		if n != test.expectedLastDequeuedItem {
			t.Fatalf("Failed test case #%d. Want %d got %d", i, test.expectedLastDequeuedItem, n)
		}
	}
}
