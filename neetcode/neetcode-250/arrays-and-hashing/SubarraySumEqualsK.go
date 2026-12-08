//go:build ignore

package main

func subarraySum(nums []int, k int) int {
	prefixes := make(map[int]int)
	prefixes[0] = 1

	res, currSum := 0, 0
	for _, num := range nums {
		currSum += num
		diff := currSum - k
		res += prefixes[diff]
		prefixes[currSum]++
	}
	return res
}
