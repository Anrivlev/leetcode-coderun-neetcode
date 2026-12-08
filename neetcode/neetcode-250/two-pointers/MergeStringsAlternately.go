//go:build ignore

package main

func mergeAlternately(word1 string, word2 string) string {
	result := make([]byte, len(word1)+len(word2))
	var l, r int
	for l < len(word1) && r < len(word2) {
		result[l+r] = word1[l]
		l++
		result[l+r] = word2[r]
		r++
	}
	for l < len(word1) {
		result[l+r] = word1[l]
		l++
	}
	for r < len(word2) {
		result[l+r] = word2[r]
		r++
	}
	return string(result)
}
