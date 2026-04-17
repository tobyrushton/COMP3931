package utils

// character safe method to limit strngs to a certain length
func TruncateString(s string, maxLength int) string {
	r := []rune(s)

	if len(r) <= maxLength {
		return s
	}
	return string(r[:maxLength])
}
