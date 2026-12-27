package tree

import (
	"runtime"
	"testing"
)

/*
TestSerializeAndUnserializeBinaryTree tests solution(s) with the following signature and problem description:

			type BinaryTreeNode struct {
				Val int
				Left *BinaryTreeNode
				Right *BinaryTreeNode
			}

			func Serialize(root *BinaryTreeNode) string
			func Deserialize(s string) *BinaryTreeNode


	     4
	    / \
	   /   \
	  2     6
	 / \   / \
	    3 5

Given a binary tree, write a serialize and deserialize function that turns it into a string representation
and back.

For example given `4,2,6,nil,3,5,nil` representing the above tree, deserialize it to a *BinaryTreeNode,
and given the *BinaryTreeNode serialize it back to `4,2,6,nil,3,5,nil`.
*/
func TestSerializeAndUnserializeBinaryTree(t *testing.T) {
	tests := []string{
		"",
		"1",
		"1,2,3",
		"1,2,nil,4",
		"1,2,3,4,nil,5,6",
		"1,2,nil,4,nil,5,6",
	}
	for i, test := range tests {
		if got := Serialize(Deserialize(test)); got != test {
			t.Fatalf("Failed test case #%d. Want %#v got %#v", i, test, got)
		}
	}
}

func TestDeserializeInvalidValue(t *testing.T) {
	if got := Deserialize("1,a"); got != nil {
		t.Fatalf("Want nil got %#v", got)
	}
}

/*
TestSerializeAllocations tests solution(s) with the following signature and problem description:

	func Serialize(root *BinaryTreeNode) string

Serializing a tree allocates memory in proportion to its number of nodes, so a balanced tree of
1,000 nodes needs a string of a few kilobytes and not megabytes.

For example given a balanced tree of 1,000 nodes, Serialize allocates fewer than 250,000 bytes.
*/
func TestSerializeAllocations(t *testing.T) {
	const budget = 250_000

	values := make([]int, 1000)
	for i := range values {
		values[i] = i
	}

	root := BalancedBinarySearchTree(values)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	Serialize(root)
	runtime.ReadMemStats(&after)

	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > budget {
		t.Fatalf("Serialize of %d nodes allocated %d bytes, want at most %d", len(values), allocated, budget)
	}
}
