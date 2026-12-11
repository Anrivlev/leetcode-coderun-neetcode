//go:build ignore

package main

func mySqrt(x int) int {
	l, r := 0, x
	res := 0
	for l <= r {
		m := l + (r-l)/2
		m2 := m * m
		if m2 < x {
			l = m + 1
			res = m
		} else if m2 > x {
			r = m - 1
		} else if m2 == x {
			return m
		}
	}
	return res
}
