# 3. longest-substring-without-repeating-characters (Medium)

- 問題: https://leetcode.com/problems/longest-substring-without-repeating-characters/
- NeetCode: https://neetcode.io/problems/longest-substring-without-repeating-characters
- カテゴリ: sliding-window

## 解法を一言で
setで出現した文字を覚えておき、右端を進めていく。被りがないうちは最大値を伸ばし、被った時点で左端を進めてsetの文字を取り除いていく。それを文字列の最終まで実施する。

## 計算量

- 時間: O(n)
- 空間: O(n)

## 詰まった点・覚えること

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-12-01 | 新規 | × | |
| 2026-12-04 | 復習 | × | |
| 2026-12-14 | 復習 | × | |
| 2026-12-16 | 復習 | ⚪︎ | |
