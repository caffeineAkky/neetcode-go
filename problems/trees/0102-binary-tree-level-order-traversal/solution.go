// Package binarytreelevelordertraversal: LeetCode 102. binary-tree-level-order-traversal
// https://leetcode.com/problems/binary-tree-level-order-traversal/
package binarytreelevelordertraversal

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func binaryTreeLevelOrderTraversal(root *TreeNode) [][]int {
	res := [][]int{}
	var dfs func(node *TreeNode, depth int)
	dfs = func(node *TreeNode, depth int) {
		if node == nil {
			return
		}
		if len(res) == depth {
			res = append(res, []int{})
		}
		res[depth] = append(res[depth], node.Val)
		dfs(node.Left, depth+1)
		dfs(node.Right, depth+1)
	}
	dfs(root, 0)
	return res
}
