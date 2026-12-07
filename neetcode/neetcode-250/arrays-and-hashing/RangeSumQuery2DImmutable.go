//go:build ignore

package main

import (
	"fmt"
)

type NumMatrix struct {
	prefixes [][]int
}

func Constructor(matrix [][]int) NumMatrix {
	n := len(matrix)
	if n == 0 {
		return NumMatrix{}
	}
	m := len(matrix[0])
	if m == 0 {
		return NumMatrix{}
	}
	prefixes := make([][]int, n)
	for i := range n {
		prefixes[i] = make([]int, m)
	}

	prefixes[0][0] = matrix[0][0]

	for i := 1; i < n; i++ {
		prefixes[i][0] = matrix[i][0] + prefixes[i-1][0]
	}

	for j := 1; j < m; j++ {
		prefixes[0][j] = matrix[0][j] + prefixes[0][j-1]
	}

	for i := 1; i < n; i++ {
		for j := 1; j < m; j++ {
			prefixes[i][j] = prefixes[i-1][j] + prefixes[i][j-1] - prefixes[i-1][j-1] + matrix[i][j]
		}
	}

	return NumMatrix{
		prefixes,
	}
}

func (this *NumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
	var A, B, C, D int
	A = this.prefixes[row2][col2]
	if row1 != 0 && col1 != 0 {
		D = this.prefixes[row1-1][col1-1]
	}
	if row1 != 0 {
		B = this.prefixes[row1-1][col2]
	}
	if col1 != 0 {
		C = this.prefixes[row2][col1-1]
	}
	return A - B - C + D
}

// Your NumMatrix object will be instantiated and called as such:
// obj := Constructor(matrix)
// param_1 := obj.SumRegion(row1,col1,row2,col2)

func main() {
	matrix := [][]int{
		[]int{2, 2, 2},
		[]int{2, 2, 2},
	}
	numMatrix := Constructor(matrix)
	fmt.Println(numMatrix.SumRegion(0, 0, 1, 2))
}
