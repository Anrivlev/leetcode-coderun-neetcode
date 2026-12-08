//go:build ignore

package main

import (
	"fmt"
	"math"
)

func minSubArrayLen(target int, nums []int) int {
	left := 0
	right := 0
	currentSum := 0
	minLength := math.MaxInt
	for right < len(nums) {
		currentSum += nums[right]
		if currentSum >= target {
			for left < right && currentSum-nums[left] >= target {
				currentSum -= nums[left]
				left++
			}
			length := right - left + 1
			if length < minLength {
				minLength = length
			}
		}
		right++
	}
	if minLength > len(nums) {
		return 0
	}
	return minLength
}

func main() {
	fmt.Println(minSubArrayLen(10, []int{2, 1, 5, 1, 5, 3}))

}
