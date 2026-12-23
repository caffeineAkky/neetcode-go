// Package reorderlist: LeetCode 143. reorder-list
// https://leetcode.com/problems/reorder-list/
package reorderlist

type ListNode struct {
	Val  int
	Next *ListNode
}

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func reorderList(head *ListNode) {
	if head == nil || head.Next == nil {
		return
	}

	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	curr := slow.Next
	slow.Next = nil

	var prev *ListNode
	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}

	first, second := head, prev
	for second != nil {
		n1, n2 := first.Next, second.Next
		first.Next = second
		second.Next = n1
		first, second = n1, n2
	}
}
