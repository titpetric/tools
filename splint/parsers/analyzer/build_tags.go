package analyzer

import (
	"regexp"
	"strings"
)

func BuildTags(src []byte) []string {
	re := regexp.MustCompile(`^\s*//\s*\+build\s+(.*)$`)

	var buildTags []string

	for _, line := range strings.Split(string(src), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			if match := re.FindStringSubmatch(line); match != nil {
				buildTags = append(buildTags, strings.TrimSpace(match[1]))
			}
			continue
		}
		break
	}

	if len(buildTags) == 1 && strings.HasPrefix(buildTags[0], "!") {
		return nil
	}

	return buildTags
}
