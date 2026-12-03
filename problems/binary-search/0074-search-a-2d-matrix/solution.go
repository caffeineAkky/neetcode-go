// Package searcha2dmatrix: LeetCode 74. search-a-2d-matrix
// https://leetcode.com/problems/search-a-2d-matrix/
package searchMatrix

// TODO: NeetCodeでSubmitが通ったコードに置き換える
func searchMatrix(matrix [][]int, target int) bool {
	low, high := 0, len(matrix)-1
	for low < high {
		middle := (low + high + 1) / 2
		if matrix[middle][0] <= target {
			low = middle
		} else {
			high = middle - 1
		}
	}
	row := low

	left, right := 0, len(matrix[row])-1
	for left <= right {
		half := (left + right) / 2
		if matrix[row][half] == target {
			return true
		} else if matrix[row][half] < target {
			left = half + 1
		} else {
			right = half - 1
		}
	}
	return false
}

