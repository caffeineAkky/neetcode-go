// Package lowestcommonancestorofabinarysearchtree: LeetCode 235. lowest-common-ancestor-of-a-binary-search-tree
// https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-search-tree/
package lowestcommonancestorofabinarysearchtree

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func lowestCommonAncestorOfABinarySearchTree(root *TreeNode, p *TreeNode, q *TreeNode) *TreeNode {
	if p.Val < root.Val && q.Val < root.Val {
		return lowestCommonAncestor(root.Left , p, q)
	}
	if root.Val < p.Val && root.Val < q.Val {
		return lowestCommonAncestor(root.Right , p, q)
	}
	return root
}
