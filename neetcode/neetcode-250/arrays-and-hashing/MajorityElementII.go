//go:build ignore

package main

func majorityElement(nums []int) []int {
	counts := make(map[int]int)

	for _, num := range nums {
		if len(counts) < 2 {
			counts[num]++
		} else {
			_, ok := counts[num]
			if ok {
				counts[num]++
			} else {
				for key, value := range counts {
					if value == 1 {
						delete(counts, key)
					} else {
						counts[key]--
					}
				}
			}
		}
	}

	keys := make([]int, 0, len(counts))
	for k := range counts {
		actualCount := 0
		for _, num := range nums {
			if num == k {
				actualCount++
			}
		}
		if actualCount > len(nums)/3 {
			keys = append(keys, k)
		}

	}
	return keys
}
