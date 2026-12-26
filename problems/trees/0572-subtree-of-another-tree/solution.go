// Package subtreeofanothertree: LeetCode 572. subtree-of-another-tree
// https://leetcode.com/problems/subtree-of-another-tree/
package subtreeofanothertree

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func subtreeOfAnotherTree(root *TreeNode, subRoot *TreeNode) bool {
	if subRoot == nil {
		return true
	}
	if root == nil {
		return false
	}
	if isSameTree(root, subRoot) {
		return true
	}
	return isSubtree(root.Left, subRoot) || isSubtree(root.Right, subRoot)
}

func isSameTree(p *TreeNode, q *TreeNode) bool {
	if p == nil && q == nil {
		return true
	}
	if p == nil || q == nil {
		return false
	}
	return p.Val == q.Val && isSameTree(p.Left, q.Left) && isSameTree(p.Right, q.Right)
}
