// Package findminimuminrotatedsortedarray: LeetCode 153. find-minimum-in-rotated-sorted-array
// https://leetcode.com/problems/find-minimum-in-rotated-sorted-array/
package findminimuminrotatedsortedarray

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func findMinimumInRotatedSortedArray(nums []int) int {
	left, right := 0, len(nums)-1

	for left < right {
		mid := (left + right) / 2
		if nums[mid] > nums[right] {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return nums[right]
}
