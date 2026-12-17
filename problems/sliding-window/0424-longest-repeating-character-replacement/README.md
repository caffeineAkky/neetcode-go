# 424. longest-repeating-character-replacement (Medium)

- 問題: https://leetcode.com/problems/longest-repeating-character-replacement/
- NeetCode: https://neetcode.io/problems/longest-repeating-character-replacement
- カテゴリ: sliding-window

## 解法を一言で
これまでの最大の最頻値を保持しておき、もし (箱の大きさ(右-左+1))-最頻値 (=置き換えが必要な数) がkより大きくなったら、箱を右にスライドさせるるだけにする。
最終的には、箱の大きさが答え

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
| 2026-12-05 | 復習 | × | |
| 2026-12-14 | 復習 | × | |
| 2026-12-16 | 復習 | ⚪︎ | |
