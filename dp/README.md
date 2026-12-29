# Dynamic Programming

Dynamic Programming (DP) and [divide-and-conquer (DNC)](../dnc) both break a problem into smaller sub-problems. DP solves each distinct sub-problem once and saves its result. When the same sub-problem comes up again, DP reuses that result.

## Implementation

The following four steps describe a typical DP approach to optimization problems.

1. Characterize an optimal solution.
2. Define the value of an optimal solution through [recursion](../recursion).
3. Compute the value of the optimal solution in a bottom-up manner.
4. Determine the optimal solution using the values computed in the previous steps.

If you only need the optimal value, you can skip step 4. When the solution itself is required, record the choices made in step 3 so you can reconstruct the solution in step 4.

There are two general approaches for writing DP algorithms: top-down and bottom-up.

### Top-Down

The top-down approach starts with the final solution and breaks it down into smaller sub-problems. The final solution is found by calculating smaller sub-problems. A caching mechanism stores each sub-problem solution and prevents unnecessary re-calculations. This technique is also known as memoization.

Memoization can improve the performance of the Fibonacci solution introduced in [recursion](../recursion/README.md).

```Go
package main

import (
	"fmt"
)

var fib = make(map[int]int)

func main() {
	for i := 1; i <= 10; i++ {
		fmt.Println(fibonacci(i))
	}
}

func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	if result, ok := fib[n]; ok {
		return result
	}
	return fibonacci(n-1) + fibonacci(n-2)
}
```

### Bottom-Up

The bottom-up approach builds the solution iteratively from smaller sub-problems towards the final solution.

```Go
package main

import (
	"fmt"
)

func fibonacci(n int) int {
	var fib = map[int]int{
		0: 0,
		1: 1,
	}

	for i := 2; i <= n; i++ {
		fib[i] = fib[i-1] + fib[i-2]
	}

	return fib[n]
}

func main() {
	for i := 1; i <= 10; i++ {
		fmt.Println(fibonacci(i))
	}
}
```

## Complexity

The complexity of DP algorithms depends on the size and structure of the sub-problems. The solution to the "House Robber" problem in the rehearsal section uses bottom-up DP and runs in O(n) time.

Top-down and bottom-up solutions to the same problem often have the same time complexity. For example, computing a Fibonacci number takes O(n) time with either top-down memoization or bottom-up iteration.

## Application

DP is well-suited for tackling complex problems, including logistics, game theory, machine learning, science, resource allocation, and investment policies. In [graph](../graph/) theory, DP is commonly used to determine the shortest path between two points. DP algorithms are particularly effective at optimizing problems with many decisions that can be made throughout multiple stages, where the goal is to identify the best set of decisions according to a given criterion.

## Rehearsal

- [Rod Cutting](./rod_cutting_test.go), [Solution](./rod_cutting.go)
- [Sum Up to Number](./sum_up_to_integer_test.go), [Solution](./sum_up_to_integer.go)
- [House Robber](./house_robber_test.go), [Solution](./house_robber.go)
- [Interleaving String](./interleaving_string_test.go), [Solution](./interleaving_string.go)
- [Min Deletions to Make a Palindrome](./min_deletions_to_make_palindrome_test.go), [Solution](./min_deletions_to_make_palindrome.go)
- [Word Distance](./word_distance_test.go), [Solution](./word_distance.go)
