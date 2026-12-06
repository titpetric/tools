package mdfmt

import (
	"os"
	"path/filepath"
	"strings"
)

type embedCache map[string][]string

func (c embedCache) embedded(dir, path string) bool {
	patterns, known := c[dir]
	if !known {
		patterns = embedPatterns(dir)
		c[dir] = patterns
	}

	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)

	for _, pattern := range patterns {
		if claims(pattern, rel) {
			return true
		}
	}

	return false
}

func claims(pattern, rel string) bool {
	pattern = strings.TrimPrefix(pattern, "all:")

	if matched, err := filepath.Match(pattern, rel); err == nil && matched {
		return true
	}

	return strings.HasPrefix(rel, strings.TrimSuffix(pattern, "/")+"/")
}

func embedPatterns(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var found []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".go" {
			continue
		}

		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}

		for _, line := range strings.Split(string(body), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "//go:embed ") {
				continue
			}
			for _, pattern := range strings.Fields(strings.TrimPrefix(line, "//go:embed ")) {
				if markdownPattern(pattern) {
					found = append(found, pattern)
				}
			}
		}
	}

	return found
}

func markdownPattern(pattern string) bool {
	trimmed := strings.TrimSuffix(strings.TrimPrefix(pattern, "all:"), "/")

	ext := filepath.Ext(trimmed)
	return ext == "" || ext == ".md" || ext == ".*"
}
