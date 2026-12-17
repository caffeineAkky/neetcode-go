// Package containerwithmostwater: LeetCode 11. container-with-most-water
// https://leetcode.com/problems/container-with-most-water/
package maxArea

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func maxArea(heights []int) int {
	left, right := 0, len(heights)-1
	width := len(heights) - 1
	res := 0

	for left < right {
		lower := min(heights[left], heights[right])
		area := lower * width
		res = max(res, area)

		if heights[left] < heights[right] {
			left++
		} else {
			right--
		}
		width = width - 1
	}
	return res
}
