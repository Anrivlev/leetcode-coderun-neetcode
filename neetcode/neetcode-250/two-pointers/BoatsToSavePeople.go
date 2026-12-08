//go:build ignore

package main

import (
	"slices"
)

func numRescueBoats(people []int, limit int) int {
	slices.Sort(people)
	l := 0
	r := len(people) - 1
	boatCount := 0
	for l < r {
		if people[l]+people[r] <= limit {
			boatCount++
			l++
			r--
		} else {
			boatCount++
			r--
		}
	}
	if l == r {
		boatCount++
	}
	return boatCount
}
