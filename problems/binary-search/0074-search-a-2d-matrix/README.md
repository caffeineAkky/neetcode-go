# 74. search-a-2d-matrix (Medium)

- 問題: https://leetcode.com/problems/search-a-2d-matrix/
- NeetCode: https://neetcode.io/problems/search-a-2d-matrix
- カテゴリ: binary-search

## 解法を一言で
縦でtargetの候補になりうるrowを2分探索で見つけた後、横でtargetを探す。
縦は1つまで絞るので切り上げとhigh-1が必要。逆に横は探索し切ってなかった時位に抜けたらいい。

## 計算量
- 時間: O(log (m+n))
- 空間: O(1)

## 詰まった点・覚えること
-

## 記録

| 日付 | 種別 | 結果 | メモ |
|---|---|---|---|
| 2026-12-03 | 新規 | × | 閉区間？とかの区別がまだわかってない。 |
| 2026-12-15 | 復習 | ⚪︎ | |
