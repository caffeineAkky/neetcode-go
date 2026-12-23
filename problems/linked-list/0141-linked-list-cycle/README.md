# 141. linked-list-cycle (Easy)

- 問題: https://leetcode.com/problems/linked-list-cycle/
- NeetCode: https://neetcode.io/problems/linked-list-cycle
- カテゴリ: linked-list

## 解法を一言で
1個ずつ進める方と2個ずつ進める方で、2個進める方が先にnilになれば循環無し、循環しているならfastがいずれslowとの差が縮まっていくのでn回以内で収まる。

愚直解としては、setにポインタを入れておく

## 計算量
- 時間: O(n)
- 空間: O(1)

## 詰まった点・覚えること

-

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-12-24 | 新規 | △ | 愚直解はすぐ思いついて正解だった |
