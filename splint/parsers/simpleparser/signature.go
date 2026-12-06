package simpleparser

import (
	"slices"
	"strings"
)

func splitTop(list string, sep byte) []string {
	var (
		parts []string
		depth int
		start int
	)

	for i := 0; i < len(list); i++ {
		switch list[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case sep:
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(list[start:i]))
				start = i + 1
			}
		}
	}

	if rest := strings.TrimSpace(list[start:]); rest != "" || len(parts) > 0 {
		parts = append(parts, rest)
	}
	return parts
}

func matchBracket(text string, open int) int {
	depth := 0
	for i := open; i < len(text); i++ {
		switch text[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func matchParen(line string, open int) int {
	depth := 0
	for i := open; i < len(line); i++ {
		switch line[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func paramGroups(list string) []paramGroup {
	list = strings.TrimSpace(list)
	if list == "" {
		return nil
	}

	items := splitTop(list, ',')
	for len(items) > 0 && strings.TrimSpace(items[len(items)-1]) == "" {
		items = items[:len(items)-1]
	}
	if len(items) == 0 {
		return nil
	}

	if !namedList(items) {
		groups := make([]paramGroup, 0, len(items))
		for _, item := range items {
			if item != "" {
				groups = append(groups, paramGroup{Type: item})
			}
		}
		return groups
	}

	var (
		groups  []paramGroup
		pending []string
	)

	for _, item := range items {
		if item == "" {
			continue
		}

		name, typ := splitParam(item)
		if typ == "" {
			pending = append(pending, name)
			continue
		}

		groups = append(groups, paramGroup{Names: append(pending, name), Type: typ})
		pending = nil
	}

	return groups
}

func namedList(items []string) bool {
	last := strings.TrimSpace(items[len(items)-1])
	if last == "" {
		return false
	}

	space := indexTop(last, ' ')
	if space < 0 {
		return false
	}
	return isIdentifier(strings.TrimSpace(last[:space]))
}

type paramGroup struct {
	Names []string
	Type  string
}

func (g paramGroup) String() string {
	if len(g.Names) == 0 {
		return g.Type
	}
	return strings.Join(g.Names, ",") + " " + g.Type
}

func splitParam(param string) (name, typ string) {
	param = strings.TrimSpace(param)
	if param == "" {
		return "", ""
	}

	space := indexTop(param, ' ')
	if space < 0 {
		if isIdentifier(param) {
			return param, ""
		}
		return "", param
	}

	head := param[:space]
	if !isIdentifier(head) {
		return "", param
	}
	return head, strings.TrimSpace(param[space+1:])
}

func indexTop(list string, sep byte) int {
	depth := 0
	for i := 0; i < len(list); i++ {
		switch list[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case sep:
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func isIdentifier(word string) bool {
	if word == "" {
		return false
	}
	for i := 0; i < len(word); i++ {
		c := word[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '_':
		case c >= '0' && c <= '9' && i > 0:
		case c >= 0x80:
		default:
			return false
		}
	}
	return !isKeyword(word)
}

func isKeyword(word string) bool {
	switch word {
	case "func", "chan", "map", "struct", "interface", "any", "error", "string",
		"bool", "byte", "rune", "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
		"float32", "float64", "complex64", "complex128":
		return true
	}
	return false
}

func resultGroups(results string) []paramGroup {
	results = strings.TrimSpace(results)
	if results == "" {
		return nil
	}

	if strings.HasPrefix(results, "(") && matchParen(results, 0) == len(results)-1 {
		return paramGroups(results[1 : len(results)-1])
	}
	return []paramGroup{{Type: results}}
}

func groupTypes(groups []paramGroup) []string {
	var types []string
	for _, group := range groups {
		typ := symbolType(group.Type)
		if typ == "" || slices.Contains(types, typ) {
			continue
		}
		types = append(types, typ)
	}
	return types
}

func groupArity(groups []paramGroup) int {
	count := 0
	for _, group := range groups {
		if len(group.Names) == 0 {
			count++
			continue
		}
		count += len(group.Names)
	}
	return count
}

func signature(name string, params, results []paramGroup) string {
	written := make([]string, 0, len(params))
	for _, group := range params {
		written = append(written, group.String())
	}

	var returns string
	switch len(results) {
	case 0:
	case 1:
		returns = results[0].Type
	default:
		rendered := make([]string, 0, len(results))
		for _, group := range results {
			rendered = append(rendered, group.Type)
		}
		returns = "(" + strings.Join(rendered, ", ") + ")"
	}

	if returns != "" {
		return name + " (" + strings.Join(written, ", ") + ") " + returns
	}
	return name + " (" + strings.Join(written, ", ") + ")"
}

func symbolType(typ string) string {
	typ = strings.TrimSpace(typ)

	switch {
	case typ == "":
		return ""

	case strings.HasPrefix(typ, "interface{"), strings.HasPrefix(typ, "interface {"):
		return "any"

	case strings.HasPrefix(typ, "*"):
		return "*" + symbolType(typ[1:])

	case strings.HasPrefix(typ, "..."):
		return "..." + symbolType(typ[3:])

	case strings.HasPrefix(typ, "[]"):
		return "[]" + symbolType(typ[2:])

	case strings.HasPrefix(typ, "map["):
		if close := matchBracket(typ, 3); close > 0 {
			return "map[" + symbolType(typ[4:close]) + "]" + symbolType(typ[close+1:])
		}

	case strings.HasPrefix(typ, "["):
		if close := matchBracket(typ, 0); close > 0 && indexTop(typ[1:close], ' ') < 0 {
			return "[]" + symbolType(typ[close+1:])
		}
	}

	return typ
}
