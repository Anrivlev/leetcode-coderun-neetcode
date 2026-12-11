//go:build ignore

package main

// Префиксы лишние
func splitArray(nums []int, k int) int {
	prefixes := make([]int, len(nums)+1)
	prefixes[0] = 0
	for i, num := range nums {
		prefixes[i+1] = prefixes[i] + num
	}
	maxNum := 0
	for _, num := range nums {
		if num > maxNum {
			maxNum = num
		}
	}
	l := maxNum
	r := prefixes[len(prefixes)-1]
	result := r
	for l <= r {
		m := l + (r-l)/2
		rangeCount := getRangeCount(nums, m)
		if rangeCount <= k {
			if m < result {
				result = m
			}
			r = m - 1
		} else {
			l = m + 1
		}
	}
	return result
}

// нужен бинарный поиск для улучшения
func getRangeCount(nums []int, maxSum int) int {
	rangeCount := 1
	currSum := 0
	for _, num := range nums {
		if currSum+num > maxSum {
			rangeCount++
			currSum = num
		} else {
			currSum += num
		}
	}
	return rangeCount
}
