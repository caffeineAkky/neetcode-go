// Package evaluatereversepolishnotation: LeetCode 150. evaluate-reverse-polish-notation
// https://leetcode.com/problems/evaluate-reverse-polish-notation/
package evalRPN

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func evalRPN(tokens []string) int {
	stack := []int{}

	for _, v := range tokens {
		switch v {
		case "+", "-", "*", "/":
			first := stack[len(stack)-2]
			next := stack[len(stack)-1]
			stack = stack[:len(stack)-2]
			var calc int

			switch v {
			case "+":
				calc = first + next
			case "-":
				calc = first - next
			case "*":
				calc = first * next
			case "/":
				calc = first / next
			}
			stack = append(stack, calc)
		default:
			num, _ := strconv.Atoi(v)
			stack = append(stack, num)
		}
	}
	res := stack[len(stack)-1]
	return res
}
