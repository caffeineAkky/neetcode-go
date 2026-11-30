// Package besttimetobuyandsellstock: LeetCode 121. best-time-to-buy-and-sell-stock
// https://leetcode.com/problems/best-time-to-buy-and-sell-stock/
package maxProfit

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func maxProfit(prices []int) int {
	left, right, res := 0, 0, 0

	for right < len(prices) - 1 {
		right++
		if prices[left] >= prices[right] {
			left = right
			continue
		}
		profit := prices[right] - prices[left]
		res = max(res, profit)
	}
	return res
}