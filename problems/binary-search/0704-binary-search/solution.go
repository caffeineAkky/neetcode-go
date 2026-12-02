// Package binarysearch: LeetCode 704. binary-search
// https://leetcode.com/problems/binary-search/
package search

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func search(nums []int, target int) int {
	left, right := 0, len(nums)-1

	for left <= right {
		half := (left + right) / 2
		if nums[half] == target {
			return half
		} else if target < nums[half] {
			right = half - 1
		} else {
			left = half + 1
		}
	}
	return -1
}

