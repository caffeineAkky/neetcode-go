# 121. best-time-to-buy-and-sell-stock (Easy)

- 問題: https://leetcode.com/problems/best-time-to-buy-and-sell-stock/
- NeetCode: https://neetcode.io/problems/best-time-to-buy-and-sell-stock
- カテゴリ: sliding-window

## 解法を一言で
rightが最後の要素を処理するまでwindowを開いてみる。

もしleftが指している値段より、rightが指している値段が大きいなら、差分を比較してmaxなprofitかを計算する。その後rightを移動。

もしleftが指している値段より、rightが指している値段が同じまたは小さい場合は、leftの最小値が見つかったということなので、以降のrightとの差分を最大化できる値ということになる。そのため、leftの位置をrightの位置に移動させる。rightも1個広げておく。

## 計算量

- 時間: O(n)
- 空間: O(1)

## 詰まった点・覚えること

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-11-30 | 新規 | △ | 少しヒントをもらったが、概ね最初の解であっていた |
| 2026-12-04 | 復習 | × | |
| 2026-12-07 | 復習 | × | |
| 2026-12-14 | 復習 | × | |
| 2026-12-16 | 復習 | ⚪︎ | |
