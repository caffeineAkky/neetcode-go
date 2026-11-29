// Package 3sum: LeetCode 15. 3sum
// https://leetcode.com/problems/3sum/
package threeSum

// TODO: NeetCodeでSubmitが通ったコードに置き換える
import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums)

	res := [][]int{}
	for i := 0; i < len(nums); i++ {
		if i != 0 && nums[i-1] == nums[i] {
			continue
		}
		left, right := i+1, len(nums)-1
		target := 0 - nums[i]
		for left < right {
			if nums[left] + nums[right] == target {
				res = append(res, []int{nums[i], nums[left], nums[right]})
				left++
				right--
				for left < right && nums[left] == nums[left-1] {
					left++
				}
			} else if nums[left] + nums[right] < target {
				left++
			} else {
				right--
			}
		}
	}
	return res
}
