// Package kokoeatingbananas: LeetCode 875. koko-eating-bananas
// https://leetcode.com/problems/koko-eating-bananas/
package kokoeatingbananas

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func kokoEatingBananas(piles []int, h int) int {
	left, right := 1, 0

	for _, p := range piles {
		right = max(right, p)
	}

	for left < right {
		mid := left + (right-left)/2
		if canFinish(piles, mid, h) {
			right = mid
		} else {
			left = mid + 1
		}
	}

	return left
}

func canFinish(piles []int, k, h int) bool {
	hours := 0
	for _, p := range piles {
		hours += (p + k - 1) / k
		if hours > h {
			return false
		}
	}
	return true
}
