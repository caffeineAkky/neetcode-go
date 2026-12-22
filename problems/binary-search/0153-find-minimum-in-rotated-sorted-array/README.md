# 153. find-minimum-in-rotated-sorted-array (Medium)

- 問題: https://leetcode.com/problems/find-minimum-in-rotated-sorted-array/
- NeetCode: https://neetcode.io/problems/find-minimum-in-rotated-sorted-array
- カテゴリ: binary-search

## 解法を一言で
左の昇順の山と右の昇順の山があるが、右の山の一番左が答え。
なので、中央と右端を比較し、中央>右端であれば左端を中央＋1へ、中央<=であれば右端を中央へ持ってくる。
そして、leftとrightが一致した時点で答えは一つに絞られる。

## 計算量
- 時間: O(logn)
- 空間: O(1)

## 詰まった点・覚えること
-

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-12-17 | 新規 | × | |
| 2026-12-21 | 新規 | ⚪︎ | |
| 2026-12-22 | 新規 | ⚪︎ | |
