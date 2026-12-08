//go:build ignore

package main

func containsNearbyDuplicate(nums []int, k int) bool {
	window := make(map[int]struct{})
	for i := range k {
		_, isIn := window[nums[i]]
		if isIn {
			return true
		}
		window[nums[i]] = struct{}{}
	}
	for i := k; i < len(nums); i++ {
		_, isIn := window[nums[i]]
		if isIn {
			return true
		}
		window[nums[i]] = struct{}{}
		delete(window, nums[i-k])
	}

	return false
}
