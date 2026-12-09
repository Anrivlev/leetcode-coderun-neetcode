//go:build ignore

package main

import (
	"fmt"
)

func decodeString(s string) string {
	decoded, _ := decode(s, 0)
	return string(decoded)
}

func decode(s string, i int) ([]byte, int) {
	res := []byte{}
	for i < len(s) {
		char := s[i]
		if char >= '0' && char <= '9' {
			var count int
			count, i = decodeCount(s, i)
			var decoded []byte
			decoded, i = decode(s, i+1)
			for range count {
				res = append(res, decoded...)
			}
			i++
		} else if char == ']' {
			return res, i
		} else {
			res = append(res, char)
			i++
		}
	}
	return res, i
}

func decodeCount(s string, i int) (int, int) {
	char := s[i]
	count := 0
	for char != '[' {
		count *= 10
		count += int(char - '0')
		i++
		char = s[i]
	}
	return count, i
}

func main() {
	fmt.Println(decodeString("2[ab3[c]]"))
}
