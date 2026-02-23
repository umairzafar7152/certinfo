package util

func RemoveDash(s string) string {
	result := make([]rune, 0, len(s))

	for _, r := range s {
		if r != '-' {
			result = append(result, r)
		}
	}
	return string(result)
}
