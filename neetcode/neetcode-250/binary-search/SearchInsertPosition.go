//go:build ignore

package main

import "fmt"

func searchInsert(nums []int, target int) int {
	l := 0
	r := len(nums)
	for l < r {
		m := l + (r-l)/2
		if nums[m] >= target {
			r = m
		} else {
			l = m + 1
		}
	}
	return l
}

func main() {
	fmt.Println(searchInsert([]int{1, 2, 3, 4}, 3))
}
