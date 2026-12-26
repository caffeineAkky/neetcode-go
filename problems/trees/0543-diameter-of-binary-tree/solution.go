// Package diameterofbinarytree: LeetCode 543. diameter-of-binary-tree
// https://leetcode.com/problems/diameter-of-binary-tree/
package diameterofbinarytree

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func diameterOfBinaryTree(root *TreeNode) int {
	best := 0

	var depth func(node *TreeNode) int
	depth = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		left := depth(node.Left)
		right := depth(node.Right)

		best = max(best, left+right)
		return 1 + max(left, right)
	}
	depth(root)
	return best
}
