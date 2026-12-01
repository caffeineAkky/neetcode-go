// Package longestsubstringwithoutrepeatingcharacters: LeetCode 3. longest-substring-without-repeating-characters
// https://leetcode.com/problems/longest-substring-without-repeating-characters/
package lengthOfLongestSubstring

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func lengthOfLongestSubstring(s string) int {
	left, res := 0, 0
	seen := make(map[byte]bool)

	for right := 0; right < len(s); right++ {
		for seen[s[right]] {
			seen[s[left]] = false
			left++
		}
		seen[s[right]] = true
		res = max(res, right-left+1)
	}
	return res
}
