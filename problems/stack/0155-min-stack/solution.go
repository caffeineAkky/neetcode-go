// Package minstack: LeetCode 155. min-stack
// https://leetcode.com/problems/min-stack/
package MinStack

// TODO: NeetCodeでSubmitが通ったコードに置き換える
type MinStack struct {
	stack []int
	ms    []int
}

func Constructor() MinStack {
	return MinStack{stack: []int{}, ms: []int{}}
}

func (this *MinStack) Push(val int) {
	this.stack = append(this.stack, val)
	if len(this.ms) == 0 || this.ms[len(this.ms)-1] >= val {
		this.ms = append(this.ms, val)
	}
}

func (this *MinStack) Pop() {
	top := this.stack[len(this.stack)-1]
	this.stack = this.stack[:len(this.stack)-1]
	if top == this.ms[len(this.ms)-1] {
		this.ms = this.ms[:len(this.ms)-1]
	}
}

func (this *MinStack) Top() int {
	return this.stack[len(this.stack)-1]
}

func (this *MinStack) GetMin() int {
	return this.ms[len(this.ms)-1]
}
