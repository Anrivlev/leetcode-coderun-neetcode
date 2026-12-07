//go:build ignore

package main

// Мое решение с картой частот
// func majorityElement(nums []int) int {
// 	frequencies := make(map[int]int)
// 	for _, num := range nums {
// 		frequencies[num]++
// 	}
// 	max := 0
// 	var maxNum int
// 	for num, count := range frequencies {
// 		if count > max {
// 			max = count
// 			maxNum = num
// 		}
// 	}
// 	return maxNum
// }

func majorityElement(nums []int) int {
	res, count := 0, 0
	for _, num := range nums {
		if count == 0 {
			res = num
			count++
		} else if res == num {
			count++
		} else {
			count--
		}
	}
	return res
}
