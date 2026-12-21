# 33. search-in-rotated-sorted-array (Medium)

- 問題: https://leetcode.com/problems/search-in-rotated-sorted-array/
- NeetCode: https://neetcode.io/problems/search-in-rotated-sorted-array
- カテゴリ: binary-search

## 解法を一言で
2分探索で中央を割り出していき、左がソート済みか右がソート済みかを判定する。
左だった場合は左の両端の間にある可能性があるか、右だった場合はその逆を確認し、あればそこまで縮める。
最後までなければ-1を返す。

## 計算量
- 時間: O(log n)
- 空間: O(1)

## 詰まった点・覚えること

-

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-12-18 | 新規 | △ | |
| 2026-12-21 | 新規 | ⚪︎ | |
