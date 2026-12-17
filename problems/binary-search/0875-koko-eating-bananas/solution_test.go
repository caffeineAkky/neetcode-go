package kokoeatingbananas

import "testing"

func TestKokoEatingBananas(t *testing.T) {
	tests := []struct {
		name  string
		piles []int
		h     int
		want  int
	}{
		{name: "NeetCode Sample Test1", piles: []int{1, 4, 3, 2}, h: 9, want: 2},
		{name: "NeetCode Sample Test2", piles: []int{25, 10, 23, 4}, h: 4, want: 25},
		{name: "シンプルな例", piles: []int{1, 2, 3, 4}, h: 4, want: 4},
		{name: "全部同じ山", piles: []int{7, 7, 7, 7}, h: 4, want: 7},
		{name: "pile1つだけ", piles: []int{7}, h: 4, want: 2},
		{name: "hが大きいなら1", piles: []int{3, 6, 7}, h: 100, want: 1},
		{name: "合計がhなら、kは1", piles: []int{3, 6, 7}, h: 16, want: 1},
		{name: "合計がh+1なら、kは2", piles: []int{3, 6, 7}, h: 15, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := kokoEatingBananas(tt.piles, tt.h)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
