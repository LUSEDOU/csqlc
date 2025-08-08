package tmplfuncs

import (
	"slices"
	"strings"
)

var knownWords = []string{
	"id",
}


func PascalCase(s string) string {
	if slices.Contains(knownWords, s) {
		return strings.ToUpper(s)
	}

	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}

func CamelCase(s string) string {
	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			if i == 0 {
				parts[i] = strings.ToLower(part[:1]) + part[1:]
			} else {
				parts[i] = strings.ToUpper(part[:1]) + part[1:]
			}
		}
	}
	return strings.Join(parts, "")
}

func Backtick(s string) string { return "`" + s + "`" }
