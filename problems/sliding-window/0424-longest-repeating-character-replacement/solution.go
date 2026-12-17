// Package longestrepeatingcharacterreplacement: LeetCode 424. longest-repeating-character-replacement
// https://leetcode.com/problems/longest-repeating-character-replacement/
package characterReplacement

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func characterReplacement(s string, k int) int {
	var count [26]int
	left, maxFreq, res := 0, 0, 0

	for right := 0; right < len(s); right++ {
		count[s[right]-'A']++
		maxFreq = max(maxFreq, count[s[right]-'A'])

		for (right-left+1)-maxFreq > k {
			count[s[left]-'A']--
			left++
		}
		res = max(res, right-left+1)
	}
	return res
}
