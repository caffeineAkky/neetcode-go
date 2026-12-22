package reverselinkedlist

import (
	"slices"
	"testing"
)

// []int → 連結リスト
func fromSlice(vals []int) *ListNode {
	dummy := &ListNode{}
	curr := dummy
	for _, v := range vals {
		curr.Next = &ListNode{Val: v}
		curr = curr.Next
	}
	return dummy.Next
}

// 連結リスト → []int
func toSlice(head *ListNode) []int {
	var res []int
	for curr := head; curr != nil; curr = curr.Next {
		res = append(res, curr.Val)
	}
	return res
}

func TestReverseLinkedList(t *testing.T) {
	tests := []struct {
		name string
		head []int
		want []int
	}{
		{name: "example 1", head: []int{1, 2, 3, 4, 5}, want: []int{5, 4, 3, 2, 1}},
		{name: "two nodes", head: []int{1, 2}, want: []int{2, 1}},
		{name: "empty", head: []int{}, want: []int{}},
		{name: "single", head: []int{1}, want: []int{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toSlice(reverseLinkedList(fromSlice(tt.head)))
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
