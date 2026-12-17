# 155. min-stack (Medium)

- 問題: https://leetcode.com/problems/min-stack/
- NeetCode: https://neetcode.io/problems/min-stack
- カテゴリ: stack

## 解法を一言で
structに通常の値と最小値用の2stackを用意する。pushとpopのたびにminの方も更新してお毛ば良い。

## 計算量
- 時間: O(1)
- 空間: O(n)

## 詰まった点・覚えること
### 返り値のない関数
func の返り値がからのものは返り値なしの関数で、returnは書かなくて良い。

### =付不等号
不等号が先
``` go
val <= min
val >= min
```

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-12-02 | 新規 | △ | 問題文の意図と=付不等号だけサポートあり |
| 2026-12-06 | 復習 | △ | |
| 2026-12-15 | 復習 | △ | |
| 2026-12-16 | 復習 | ⚪︎ | |
