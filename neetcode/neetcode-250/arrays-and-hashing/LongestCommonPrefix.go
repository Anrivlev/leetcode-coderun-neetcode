package arraysandhashing

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}
	first := strs[0]
	for j := range first {
		for i := 1; i < len(strs); i++ {
			if j >= len(strs[i]) || first[j] != strs[i][j] {
				return first[:j]
			}
		}
	}

	return first
}
