// Package invertbinarytree: LeetCode 226. invert-binary-tree
// https://leetcode.com/problems/invert-binary-tree/
package invertbinarytree

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func invertBinaryTree() {
	if root == nil {
		return nil
	}
	root.Left, root.Right = invertTree(root.Right), invertTree(root.Left)
	return root
}
