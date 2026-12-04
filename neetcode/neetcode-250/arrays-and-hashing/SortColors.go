package main

func sortColors(nums []int) {
	frequencies := make([]int, 3)
	for _, num := range nums {
		frequencies[num]++
	}
	i := 0
	for color, count := range frequencies {
		for range count {
			nums[i] = color
			i++
		}
	}
}
