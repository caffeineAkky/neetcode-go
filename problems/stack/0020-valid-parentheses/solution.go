// Package validparentheses: LeetCode 20. valid-parentheses
// https://leetcode.com/problems/valid-parentheses/
package isValid

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func isValid(s string) bool {
	if len(s)%2 != 0 {
		return false
	}

	stack := []rune{}
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	
	for _, v := range s {
		open, isClose := pairs[v]
		if !isClose {
			stack = append(stack, v)
			continue
		}
		if len(stack) == 0 || stack[len(stack)-1] != open {
			return false
		}
		stack = stack[:len(stack)-1]
	}
	return len(stack) == 0
}


