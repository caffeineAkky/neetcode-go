# 424. longest-repeating-character-replacement (Medium)

- 問題: https://leetcode.com/problems/longest-repeating-character-replacement/
- NeetCode: https://neetcode.io/problems/longest-repeating-character-replacement
- カテゴリ: sliding-window

## 解法を一言で
最頻値を保持しておく配列を作り、置き換えなければならない文字数が超えるまでループさせる。そのタイミングでleftを移動させる。各時点での最大値を取得しておき、それをリターンする。

## 計算量
- 時間: O(n)
- 空間: O(1)

## 詰まった点・覚えること
### 初見解答
1. 文字の始点を見つける
2. そこからk回、始点以外の文字を始点として見る(もしくはインデックス保持)
3. maxで比較
4. leftが次の文字になるまで移動

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-12-02 | 新規 | × | |
