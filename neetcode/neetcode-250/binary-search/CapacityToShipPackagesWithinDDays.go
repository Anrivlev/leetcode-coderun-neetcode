//go:build ignore

package main

import "fmt"

func shipWithinDays(weights []int, days int) int {
	maxWeight := 0
	for _, weight := range weights {
		if weight > maxWeight {
			maxWeight = weight
		}
	}
	l := maxWeight
	r := maxWeight * len(weights)
	capacity := r
	for l <= r {
		m := l + (r-l)/2
		dayCount := getDayCount(weights, m)
		if dayCount <= days {
			r = m - 1
			if m < capacity {
				capacity = m
			}
		} else {
			l = m + 1
		}
	}
	return capacity
}

func getDayCount(weights []int, capacity int) int {
	dayCount := 1
	currentWeight := 0
	for _, weight := range weights {
		if currentWeight+weight > capacity {
			dayCount++
			currentWeight = weight
		} else {
			currentWeight += weight
		}
	}
	return dayCount
}

func main() {
	fmt.Println(getDayCount([]int{10, 50, 50, 10}, 59))
}
