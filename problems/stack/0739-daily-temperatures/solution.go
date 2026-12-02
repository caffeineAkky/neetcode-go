// Package dailytemperatures: LeetCode 739. daily-temperatures
// https://leetcode.com/problems/daily-temperatures/
package dailytemperatures

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func dailyTemperatures(temperatures []int) []int {
	res := make([]int, len(temperatures))
	stack := []int{}

	for i, t := range temperatures {
		for len(stack) > 0 && t > temperatures[stack[len(stack)-1]] {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			res[j] = i - j
		}
		stack = append(stack, i)
	}
	return res
}

