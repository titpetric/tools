package grouping

import (
	"strings"
	"unicode"
)

func toSnake(input string) string {
	input = strings.TrimSpace(input)
	buffer := make([]rune, 0, len(input)+3)

	var prev, curr rune
	for _, next := range input {
		switch {
		case isDelimiter(curr):
			if !isDelimiter(prev) {
				buffer = append(buffer, '_')
			}
		case isUpper(curr):
			if isLower(prev) || (isUpper(prev) && isLower(next)) {
				buffer = append(buffer, '_')
			}
			buffer = append(buffer, toLower(curr))
		case curr != 0:
			buffer = append(buffer, toLower(curr))
		}
		prev, curr = curr, next
	}

	if len(input) > 0 {
		if isUpper(curr) && isLower(prev) && prev != 0 {
			buffer = append(buffer, '_')
		}
		buffer = append(buffer, toLower(curr))
	}

	return string(buffer)
}

func getSingular(word string) string {
	if word == "" {
		return word
	}

	lower := strings.ToLower(word)

	irregulars := map[string]string{
		"children": "child",
		"geese":    "goose",
		"men":      "man",
		"women":    "woman",
		"teeth":    "tooth",
		"feet":     "foot",
		"mice":     "mouse",
		"people":   "person",
	}

	if singular, known := irregulars[lower]; known {
		if word[0] >= 'A' && word[0] <= 'Z' {
			return strings.ToUpper(singular[:1]) + singular[1:]
		}
		return singular
	}

	switch {
	case strings.HasSuffix(lower, "ies") && len(word) > 3:
		return word[:len(word)-3] + "y"
	case strings.HasSuffix(lower, "sses"), strings.HasSuffix(lower, "xes"),
		strings.HasSuffix(lower, "ches"), strings.HasSuffix(lower, "shes"):
		return word[:len(word)-2]
	case strings.HasSuffix(lower, "es"):
		return word[:len(word)-2]
	case strings.HasSuffix(lower, "s") && !strings.HasSuffix(lower, "ss"):
		return word[:len(word)-1]
	}

	return word
}

func getBaseNoun(word string) string {
	if !strings.HasSuffix(word, "er") || len(word) <= 2 {
		return word
	}

	base := word[:len(word)-2]

	if len(base) > 1 && base[len(base)-1] == base[len(base)-2] {
		base = base[:len(base)-1]
	}

	return base
}

func splitCamelCase(word string) []string {
	if word == "" {
		return nil
	}

	var (
		parts   []string
		current strings.Builder
	)

	for i, r := range word {
		if i > 0 && r >= 'A' && r <= 'Z' && current.Len() > 0 {
			parts = append(parts, current.String())
			current.Reset()
		}
		current.WriteRune(r)
	}

	if current.Len() > 0 {
		parts = append(parts, current.String())
	}

	return parts
}

func isLower(r rune) bool { return r >= 'a' && r <= 'z' }
func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }

func isDelimiter(r rune) bool {
	return r == '-' || r == '_' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

func toLower(r rune) rune {
	if isUpper(r) {
		return r + 32
	}
	return r
}

func isExported(name string) bool {
	for _, r := range name {
		return unicode.IsUpper(r)
	}
	return false
}
