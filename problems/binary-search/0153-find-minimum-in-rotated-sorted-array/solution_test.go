package findminimuminrotatedsortedarray

import "testing"

func TestFindMinimumInRotatedSortedArray(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "Neet Sample1", nums: []int{3, 4, 5, 6, 1, 2}, want: 1},
		{name: "Neet Sample2", nums: []int{4, 5, 0, 1, 2, 3}, want: 0},
		{name: "Neet Sample3", nums: []int{4, 5, 6, 7}, want: 4},
		{name: "配列が1個", nums: []int{4}, want: 4},
		{name: "マイナスが答え", nums: []int{4, 5, -2, -1}, want: -2},
		{name: "極端に大きい数と小さい数", nums: []int{4, 1000, -1000, -500}, want: -1000},
		{name: "左端が最小", nums: []int{1, 2, 3, 4}, want: 1},
		{name: "右端が最小", nums: []int{2, 4, 6, 1}, want: 1},
		{name: "最小が0", nums: []int{4, 6, 0, 2}, want: 0},
		{name: "要素2個・回転あり", nums: []int{2, 1}, want: 1},
		{name: "要素2個・回転なし", nums: []int{1, 2}, want: 1},
		{name: "奇数長", nums: []int{3, 4, 5, 1, 2}, want: 1},
		{name: "回転が1回", nums: []int{6, 1, 2, 3, 4, 5}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findMinimumInRotatedSortedArray(tt.nums)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
