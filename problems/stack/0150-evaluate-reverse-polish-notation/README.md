# 150. evaluate-reverse-polish-notation (Medium)

- 問題: https://leetcode.com/problems/evaluate-reverse-polish-notation/
- NeetCode: https://neetcode.io/problems/evaluate-reverse-polish-notation
- カテゴリ: stack

## 解法を一言で
オペレーターだったら2個取り出して計算してスライスの最後に入れる、数字だったらスライスに足していく、最後は計算結果を返す

## 計算量
- 時間: O(n)
- 空間: O(n)

## 詰まった点・覚えること
### Goの割り算の小数点以下の扱い
整数同士の割り算は「0の方向に切り捨て」と決まっている。

### GoのSwitch
switchとcaseのインデントは合わせる。

また、caseが終わると自動でswitchを抜ける(breakは不要)
``` go
switch v {
case "a":
    ~~
case "b":
    ~~~
default:
    ~~
}
```

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-12-02 | 新規 | △ | |
| 2026-12-06 | 復習 | ⚪︎ | |
