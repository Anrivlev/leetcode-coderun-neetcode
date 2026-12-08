//go:build ignore

package main

import (
	"fmt"
)

func firstMissingPositive(nums []int) int {
	n := len(nums)
	for i := range nums {
		num := nums[i]
		for num != i+1 && num <= n && num > 0 {
			swap := nums[num-1]
			if num == swap {
				break
			}
			nums[num-1] = num
			num = swap
			nums[i] = swap
		}
	}
	missing := 1
	for i, num := range nums {
		if num != i+1 {
			break
		}
		missing = num + 1
	}
	return missing
}

func main() {
	fmt.Println(firstMissingPositive([]int{1, 2, 4, 5, 6, 3, 1}))
}
