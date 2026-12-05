# 15. 3sum (Medium)

- 問題: https://leetcode.com/problems/3sum/
- NeetCode: https://neetcode.io/problems/3sum
- カテゴリ: two-pointers

## 解法を一言で
ソートした後、1地点を固定してtwo pointersを使用する。
今回は値の組み合わせが重複する場合は弾く必要があるので、外側のiループと内側のright leftの2箇所で重複を防ぐことで、全体として重複カウントを防ぐことができる。

## 計算量
- 時間: O(n^2)
- 空間: O(n)

## 詰まった点・覚えること
### ソート
昇順なら、slices.Sort(nums)と簡単に書ける。
import slicesする必要はあるけど。

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-11-30 | 新規 | × | |
| 2026-12-04 | 復習 | × | |
