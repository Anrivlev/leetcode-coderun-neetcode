//go:build ignore

package main

/**
 * Forward declaration of guess API.
 * @param  num   your guess
 * @return 	     -1 if num is higher than the picked number
 *			      1 if num is lower than the picked number
 *               otherwise return 0
 * func guess(num int) int;
 */

func guessNumber(n int) int {
	l, r := 1, n+1
	for l < r {
		m := l + (r-l)/2
		guessResult := guess(m)
		switch guessResult {
		case 0:
			return m
		case 1:
			l = m + 1
		case -1:
			r = m - 1
		}
	}
	return l
}

func guess(num int) int {
	secret := 4
	if num == secret {
		return 0
	}
	if num < secret {
		return 1
	}
	return -1
}
