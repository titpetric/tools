package simpleparser

import (
	"sort"
)

func uses(src *source) []string {
	seen := map[string]bool{}

	for i := 0; i < src.len(); i++ {
		eachSelector(src.codeLine(i), func(pkg, _ string) {
			seen[pkg] = true
		})
	}

	if len(seen) == 0 {
		return nil
	}

	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)

	return names
}
