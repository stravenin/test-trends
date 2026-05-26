package normalizer

import "strings"

const MaxQueryLength = 256

func NormalizeQuery(query string) string {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	return strings.Join(fields, " ")
}

func QueryLength(query string) int {
	return len([]rune(query))
}
