//go:build ignore

package main

func validPalindrome(s string) bool {
	left := 0
	right := len(s) - 1
	isDeleted := false
	for left < right {
		if s[left] == s[right] {
			left++
			right--
			continue
		}
		if isDeleted {
			return false
		}
		return isPalindrome(s, left+1, right) || isPalindrome(s, left, right-1)
	}
	return true
}

func isPalindrome(s string, l, r int) bool {
	for l < r {
		if s[l] != s[r] {
			return false
		}
		l++
		r--
	}
	return true
}
