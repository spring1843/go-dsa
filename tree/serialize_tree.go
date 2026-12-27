package tree

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	delimiter = ","
	nilNode   = "nil"
)

// BinaryTreeNode is a node in a Binary Tree of integers.
type BinaryTreeNode struct {
	// Val is an integer value of a node in a Binary Tree
	Val int

	// Left is the left node in a binary tree
	Left *BinaryTreeNode

	// Right is the right node in a binary tree
	Right *BinaryTreeNode
}

// Serialize serializes a given binary tree into a string in O(n) time and O(n) space.
func Serialize(root *BinaryTreeNode) string {
	if root == nil {
		return ""
	}

	var result strings.Builder
	queue := []*BinaryTreeNode{root}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node == nil {
			result.WriteString(nilNode + delimiter)
		} else {
			result.WriteString(strconv.Itoa(node.Val) + delimiter)
			queue = append(queue, node.Left, node.Right)
		}
	}

	output := result.String()

	for strings.HasSuffix(output, nilNode+delimiter) {
		output = strings.TrimSuffix(output, nilNode+delimiter)
	}
	for strings.HasSuffix(output, delimiter) {
		output = strings.TrimSuffix(output, delimiter)
	}

	return output
}

// Deserialize a string into a binary tree in O(n) time and O(n) space. It returns nil if the
// string contains a value that is not an integer.
func Deserialize(s string) *BinaryTreeNode {
	if s == "" {
		return nil
	}

	nodes, err := parseNodes(s)
	if err != nil {
		return nil
	}

	i := 1
	for _, node := range nodes {
		if node == nil {
			continue
		}

		if i >= len(nodes) {
			continue
		}
		if nodes[i] != nil {
			node.Left = nodes[i]
		}
		i++

		if i >= len(nodes) {
			continue
		}
		if nodes[i] != nil {
			node.Right = nodes[i]
		}
		i++
	}

	return nodes[0]
}

func parseNodes(s string) ([]*BinaryTreeNode, error) {
	nodes := []*BinaryTreeNode{}

	for node := range strings.SplitSeq(s, delimiter) {
		if node == nilNode {
			nodes = append(nodes, nil)
			continue
		}
		value, err := strconv.Atoi(node)
		if err != nil {
			return nil, fmt.Errorf("failed parsing node %q: %w", node, err)
		}
		nodes = append(nodes, &BinaryTreeNode{Val: value, Left: nil, Right: nil})
	}

	return nodes, nil
}
