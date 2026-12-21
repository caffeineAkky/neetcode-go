// Package mergetwosortedlists: LeetCode 21. merge-two-sorted-lists
// https://leetcode.com/problems/merge-two-sorted-lists/
package mergetwosortedlists

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func mergeTwoSortedLists(list1 *ListNode, list2 *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy

	for list1 != nil && list2 != nil {
		if list1.Val <= list2.Val {
			tail.Next = list1
			list1 = list1.Next
		} else {
			tail.Next = list2
			list2 = list2.Next
		}
		tail = tail.Next
	}

	if list1 != nil {
		tail.Next = list1
	} else {
		tail.Next = list2
	}

	return dummy.Next
}
