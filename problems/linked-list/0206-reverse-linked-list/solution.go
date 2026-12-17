// Package reverselinkedlist: LeetCode 206. reverse-linked-list
// https://leetcode.com/problems/reverse-linked-list/
package reverselinkedlist

type ListNode struct {
 	Val int
    Next *ListNode
}

func reverseLinkedList(head *ListNode) *ListNode {
	var prev *ListNode
	curr := head

	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}

	return prev
}
