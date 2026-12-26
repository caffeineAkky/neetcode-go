// Package sametree: LeetCode 100. same-tree
// https://leetcode.com/problems/same-tree/
package sametree

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func sameTree(p *TreeNode, q *TreeNode) bool {
	if p == nil && q == nil {
		return true
	}

	if p == nil || q == nil {
		return false
	}

	if p.Val != q.Val {
		return false
	}

	return isSameTree(p.Left, q.Left) && isSameTree(p.Right, q.Right)
}
