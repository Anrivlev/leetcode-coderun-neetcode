package arraysandhashing

func removeElement(nums []int, val int) int {
	count := 0
	for i, num := range nums {
		if num == val {
			count++
		} else if count > 0 {
			nums[i-count] = num
		}
	}
	return len(nums) - count
}
