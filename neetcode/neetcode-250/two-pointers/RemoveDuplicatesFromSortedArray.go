//go:build ignore

package main

func removeDuplicates(nums []int) int {
	skip := 0
	for i := 1; i < len(nums); i++ {
		if nums[i-1] == nums[i] {
			skip++
		}
		nums[i-skip] = nums[i]
	}
	return len(nums) - skip
}
