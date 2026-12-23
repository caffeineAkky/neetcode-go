// Package removenthnodefromendoflist: LeetCode 19. remove-nth-node-from-end-of-list
// https://leetcode.com/problems/remove-nth-node-from-end-of-list/
package removenthnodefromendoflist

type ListNode struct {
	Val  int
	Next *ListNode
}

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func removeNthNodeFromEndOfList(head *ListNode, n int) *ListNode {
	dummy := &ListNode{Next: head}
	slow, fast := dummy, head

	for i := 0; i < n; i++ {
		fast = fast.Next
	}

	for fast != nil {
		slow = slow.Next
		fast = fast.Next
	}

	slow.Next = slow.Next.Next

	return dummy.Next
}
