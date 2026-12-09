//go:build ignore

package main

import (
	"fmt"
)

func asteroidCollision(asteroids []int) []int {
	stack := []int{}
	for _, asteroid := range asteroids {
		if len(stack) == 0 || asteroid > 0 {
			stack = append(stack, asteroid)
			continue
		}
		for len(stack) > 0 {
			prev := stack[len(stack)-1]
			if prev < 0 {
				stack = append(stack, asteroid)
				break
			}
			if prev == -asteroid {
				stack = stack[:len(stack)-1]
				break
			}
			if prev > -asteroid {
				break
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				stack = append(stack, asteroid)
				break
			}
		}

	}
	return stack
}

func main() {
	fmt.Println(asteroidCollision([]int{2, 4, -4, -1}))
}
