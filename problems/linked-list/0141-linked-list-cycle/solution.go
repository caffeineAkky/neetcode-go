// Package linkedlistcycle: LeetCode 141. linked-list-cycle
// https://leetcode.com/problems/linked-list-cycle/
package linkedlistcycle

type ListNode struct {
	Val  int
	Next *ListNode
}

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func linkedListCycle(head *ListNode) bool {
	slow, fast := head, head

	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}
