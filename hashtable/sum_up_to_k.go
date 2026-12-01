package hashtable

// SumUpToK solves the problem in O(n) time and O(n) space.
func SumUpToK(numbers []int, k int) []int {
	hash := make(map[int]int, len(numbers))
	for i, n := range numbers {
		if j, ok := hash[k-n]; ok {
			return []int{j, i}
		}
		hash[n] = i
	}
	return []int{}
}
