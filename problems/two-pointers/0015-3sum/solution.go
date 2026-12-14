// Package 3sum: LeetCode 15. 3sum
// https://leetcode.com/problems/3sum/
package threeSum

// TODO: NeetCodeでSubmitが通ったコードに置き換える
import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	res := [][]int{}

	for i := 0; i < len(nums)-2; i++ {
		if nums[i] > 0 {
			break
		}
		if i != 0 && nums[i] == nums[i-1] {
			continue
		}
		l := i + 1
		r := len(nums)-1
		for l < r {
			if nums[i] + nums[l] + nums[r] == 0 {
				res = append(res, []int{nums[i], nums[l], nums[r]})
				l++
				r--
				for l < r && nums[l] == nums[l-1] {
					l++
				}
			} else if nums[i] + nums[l] + nums[r] < 0 {
				l++
			} else {
				r--
			}
		}
	}
	return res
}

