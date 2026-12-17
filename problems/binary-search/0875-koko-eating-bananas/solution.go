// Package kokoeatingbananas: LeetCode 875. koko-eating-bananas
// https://leetcode.com/problems/koko-eating-bananas/
package kokoeatingbananas

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func kokoEatingBananas(piles []int, h int) int {
	left, right := 1, 0

	for _, v := range piles {
		if v > right {
			right = v
		}
	}

	for left < right {
		middle := (left + right) / 2
		if canEat(piles, middle, h) {
			right = middle
		} else {
			left = middle + 1
		}
	}
	return left
}

func canEat(piles []int, k, h int) bool {
	hours := 0
	for _, p := range piles {
		hours += (p + k - 1) / k
		if hours > h {
			return false
		}
	}
	return true
}
