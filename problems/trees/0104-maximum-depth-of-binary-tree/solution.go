// Package maximumdepthofbinarytree: LeetCode 104. maximum-depth-of-binary-tree
// https://leetcode.com/problems/maximum-depth-of-binary-tree/
package maximumdepthofbinarytree

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func maximumDepthOfBinaryTree() {
	if root == nil {
		return 0
	}
	return 1 + max(maxDepth(root.Left), maxDepth(root.Right))
}
