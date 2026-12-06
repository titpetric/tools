package analyzer

import (
	"regexp"
	"strings"
)

// BuildTags returns the expressions of the +build lines above the package clause.
func BuildTags(src []byte) []string {
	// Regular expression to match build tags in comments.
	re := regexp.MustCompile(`^\s*//\s*\+build\s+(.*)$`)

	var buildTags []string

	// A +build line below the package clause is a string or a comment in the
	// code, and neither constrains the build.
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

	// If a build tag is `!jq` (starts with !), consider it
	// as if it's not present.
	if len(buildTags) == 1 && strings.HasPrefix(buildTags[0], "!") {
		return nil
	}

	return buildTags
}
