//go:build ignore

package main

func rotate(nums []int, k int) {
	reverse(nums, 0, len(nums)-1)
	reverse(nums, 0, (k)%len(nums)-1)
	reverse(nums, k%len(nums), len(nums)-1)
}

func reverse(nums []int, l, r int) {
	for l < r {
		nums[l], nums[r] = nums[r], nums[l]
		l++
		r--
	}
}
