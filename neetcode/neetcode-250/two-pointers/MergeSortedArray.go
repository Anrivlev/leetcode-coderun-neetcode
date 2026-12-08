//go:build ignore

package main

import (
	"fmt"
)

func merge(nums1 []int, m int, nums2 []int, n int) {
	i := m - 1
	j := n - 1
	for i >= 0 && j >= 0 {
		if nums1[i] >= nums2[j] {
			nums1[i+j+1] = nums1[i]
			i--
		} else {
			nums1[i+j+1] = nums2[j]
			j--
		}
	}
	for j >= 0 {
		nums1[i+j+1] = nums2[j]
		j--
	}
}

func main() {
	nums1 := []int{1, 2, 3, 0, 0}
	nums2 := []int{1, 2}
	merge(nums1, 3, nums2, 2)
	fmt.Println(nums1)
}
