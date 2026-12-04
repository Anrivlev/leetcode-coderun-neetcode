package main

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}
	var commonPrefix = []rune{}
	strings := [][]rune{}
	for _, str := range strs {
		strings = append(strings, []rune(str))
	}
	for i := 0; i < len(strings[0]); i++ {
		currChar := strings[0][i]
		for j := 1; j < len(strings); j++ {
			if i >= len(strings[j]) || currChar != strings[j][i] {
				return string(commonPrefix)
			}
		}
		commonPrefix = append(commonPrefix, currChar)
	}
	return string(commonPrefix)
}
