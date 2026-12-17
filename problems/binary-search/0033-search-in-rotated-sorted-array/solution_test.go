package searchinrotatedsortedarray

import "testing"

func TestSearchInRotatedSortedArray(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{name: "example 1", nums: []int{3, 4, 5, 6, 1, 2}, target: 1, want: 4},
		{name: "example 2", nums: []int{3, 5, 6, 0, 1, 2}, target: 4, want: -1},
		{name: "numsが奇数個", nums: []int{3, 5, 6, 1, 2}, target: 6, want: 2},
		{name: "numsが1個でtargetあり", nums: []int{3}, target: 3, want: 0},
		{name: "numsが1個でtargetなし", nums: []int{3}, target: 2, want: -1},
		{name: "numsが回転なしtargetあり", nums: []int{2, 5}, target: 2, want: 0},
		{name: "numsが回転なしtargetあり", nums: []int{2, 5}, target: 5, want: 1},
		{name: "numsが回転なしtargetなし", nums: []int{2, 5}, target: 3, want: -1},
		{name: "numsが回転ありtargetなし", nums: []int{5, 2}, target: 3, want: -1},
		{name: "numsがrotateされていない", nums: []int{1, 2, 3, 4, 5}, target: 1, want: 0},
		{name: "左の山が小さい", nums: []int{6, 7, 1, 2, 4}, target: 6, want: 0},
		{name: "左の山が大きい", nums: []int{2, 4, 6, 7, 1}, target: 4, want: 1},
		{name: "targetが末尾", nums: []int{6, 7, 1, 2, 4}, target: 4, want: 4},
		{name: "全要素より小さいtarget", nums: []int{6, 7, 1, 2, 4}, target: -100, want: -1},
		{name: "全要素より大きいtarget", nums: []int{6, 7, 1, 2, 4}, target: 100, want: -1},
		{name: "右の山に入るがないtarget", nums: []int{6, 7, 1, 2, 4}, target: 3, want: -1},
		{name: "回転なし、右の山", nums: []int{1, 2, 3, 4, 5}, target: 4, want: 3},
		{name: "回転あり、左の山", nums: []int{4, 5, 6, 7, 0, 1, 2}, target: 6, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchInRotatedSortedArray(tt.nums, tt.target)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
				t.Errorf("search(%v, %d) = %d, want %d", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}
