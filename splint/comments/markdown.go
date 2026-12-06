package comments

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	listMarker    = regexp.MustCompile(`^\s*[*+] `)
	orderedMarker = regexp.MustCompile(`^\s*[0-9]+\) `)
	linkReference = regexp.MustCompile(`^\s*\[[^\]]+\]:\s`)
)

// CanonicalMarkdown reports the ways a doc comment departs from canonical markdown.
func CanonicalMarkdown(doc string) []string {
	doc = strings.TrimRight(doc, "\n")
	if strings.TrimSpace(doc) == "" {
		return nil
	}

	var issues []string
	fenced, blank, heading := false, 0, 0

	for index, line := range strings.Split(doc, "\n") {
		number := index + 1

		if fence(line) != "" {
			if strings.TrimRight(line, " \t") != line {
				issues = append(issues, fmt.Sprintf("line %d has trailing space", number))
			}
			fenced = !fenced
			blank = 0
			continue
		}
		if fenced {
			continue
		}

		if strings.TrimRight(line, " \t") != line {
			issues = append(issues, fmt.Sprintf("line %d has trailing space", number))
		}

		if strings.TrimSpace(line) == "" {
			blank++
			if blank == 2 {
				issues = append(issues, fmt.Sprintf("line %d follows a blank line", number))
			}
			continue
		}
		blank = 0

		if strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "    ") {
			continue
		}

		trimmed := strings.TrimSpace(line)
		if listMarker.MatchString(line) {
			issues = append(issues, fmt.Sprintf("line %d uses * or + as a list marker", number))
		}
		if orderedMarker.MatchString(line) {
			issues = append(issues, fmt.Sprintf("line %d uses ) as an ordered list marker", number))
		}
		if linkReference.MatchString(line) {
			issues = append(issues, fmt.Sprintf("line %d defines a reference link", number))
		}
		if strings.Contains(line, "] (") {
			issues = append(issues, fmt.Sprintf("line %d has a space before a link target", number))
		}
		if spaceInCodeSpan(line) {
			issues = append(issues, fmt.Sprintf("line %d has a space inside a code span", number))
		}
		if strings.Count(trimmed, "`")%2 == 1 {
			issues = append(issues, fmt.Sprintf("line %d has an unbalanced backtick", number))
		}
		if level, ok := headingLevel(trimmed); ok {
			if level > 6 {
				issues = append(issues, fmt.Sprintf("line %d has a heading deeper than six", number))
			}
			if len(trimmed) > level && trimmed[level] != ' ' {
				issues = append(issues, fmt.Sprintf("line %d has no space after the heading marker", number))
			}
			if heading > 0 && level > heading+1 {
				issues = append(issues, fmt.Sprintf("line %d jumps a heading level", number))
			}
			heading = level
		}
	}

	return issues
}

// fence reports a fenced code block marker, which indents by three spaces at most.
func fence(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return ""
	}
	switch {
	case strings.HasPrefix(trimmed, "```"):
		return "```"
	case strings.HasPrefix(trimmed, "~~~"):
		return "~~~"
	}
	return ""
}

// spaceInCodeSpan reports a space just inside a pair of backticks.
func spaceInCodeSpan(line string) bool {
	for i := 0; i < len(line); i++ {
		if line[i] != '`' {
			continue
		}
		end := strings.IndexByte(line[i+1:], '`')
		if end < 0 {
			return false
		}
		end += i + 1
		if line[i+1] == ' ' || line[i+1] == '\t' || line[end-1] == ' ' || line[end-1] == '\t' {
			return true
		}
		i = end
	}
	return false
}

// headingLevel reports how many # open a line.
func headingLevel(line string) (int, bool) {
	level := 0
	for level < len(line) && line[level] == '#' {
		level++
	}
	return level, level > 0
}
