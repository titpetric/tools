package grouping

import (
	"path"
	"strings"
)

var allowlist = []string{
	"model*.go",
	"types*.go",
}

func checkPatterns(patterns []string, base, baseStem string) bool {
	for _, pattern := range patterns {
		if matched, err := path.Match(pattern, base); err == nil && matched {
			return true
		}
		if baseStem == strings.TrimSuffix(pattern, ".go") {
			return true
		}
	}
	return false
}

func matchFilenames(name, receiver, defaultFile string) []string {
	var result, partials []string

	name = strings.TrimPrefix(name, "New")

	if name != "" {
		name = strings.ToUpper(name[:1]) + name[1:]
	}

	snakeName := toSnake(receiver + name)
	for {
		lastIndex := strings.LastIndex(snakeName, "_")
		if lastIndex == -1 {
			break
		}

		partials = append(partials, snakeName)
		snakeName = snakeName[:lastIndex]
	}
	partials = append(partials, snakeName)

	var suffix string
	for _, partial := range partials {
		result = append(result, matchFilename(partial+suffix))

		if singular := getSingular(partial); singular != partial {
			result = append(result, matchFilename(singular+suffix))
		}

		if base := getBaseNoun(partial); base != partial {
			result = append(result, matchFilename(base+suffix))
		}

		if strings.Count(partial, "_") == 1 {
			suffix = "*"
		}
	}

	if name == "Error" || strings.Contains(receiver, "Err") {
		result = append(result, "errors.go")
	}

	if receiver != "" {
		if parts := splitCamelCase(receiver); len(parts) > 1 {
			result = append(result, matchFilename(parts[len(parts)-1]))
		}
	}

	result = append(result, defaultFile)

	return append(result, allowlist...)
}

func matchFilename(name string) string {
	return toSnake(name) + ".go"
}
