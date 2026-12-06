package simpleparser

import (
	"slices"
	"strings"
	"unicode"

	"github.com/titpetric/tools/splint/model"
)

func (f *file) references(src *source, from, column, to int, shadowed []string) model.StringSet {
	var refs model.StringSet

	locals := bodyLocals(src, from, to)

	for i := from; i <= to && i < src.len(); i++ {
		code := src.codeLine(i)
		if i == from && column > 0 && column < len(code) {
			code = strings.Repeat(" ", column) + code[column:]
		}

		eachSelector(code, func(pkg, symbol string) {
			if pkg == "internal" || !exported(symbol) {
				return
			}
			if f.names[pkg] || locals[pkg] || slices.Contains(shadowed, pkg) {
				return
			}
			if refs == nil {
				refs = model.NewStringSet()
			}
			if !slices.Contains(refs[pkg], symbol) {
				refs.Add(pkg, symbol)
			}
		})
	}

	return refs
}

type selector struct {
	pkg    string
	symbol string
}

func eachSelector(line string, fn func(pkg, symbol string)) {
	for i := 0; i < len(line); i++ {
		if line[i] != '.' {
			continue
		}

		if strings.HasPrefix(line[i:], "...") {
			i += 2
			continue
		}

		left, start := identifierBefore(line, i)
		right, end := identifierAfter(line, i+1)
		if left == "" || right == "" {
			i = end
			continue
		}

		if start > 0 && !afterEllipsis(line, start) && (line[start-1] == '.' || isIdentifierByte(line[start-1])) {
			i = end
			continue
		}

		fn(left, right)
		i = end
	}
}

func afterEllipsis(line string, start int) bool {
	return start >= 3 && line[start-3:start] == "..."
}

func selectors(line string) []selector {
	var found []selector

	eachSelector(line, func(pkg, symbol string) {
		found = append(found, selector{pkg: pkg, symbol: symbol})
	})

	return found
}

func identifierBefore(line string, index int) (string, int) {
	end := index
	start := end
	for start > 0 && isIdentifierByte(line[start-1]) {
		start--
	}
	if start == end {
		return "", index
	}
	word := line[start:end]
	if word[0] >= '0' && word[0] <= '9' {
		return "", index
	}
	return word, start
}

func identifierAfter(line string, index int) (string, int) {
	end := index
	for end < len(line) && isIdentifierByte(line[end]) {
		end++
	}
	if end == index {
		return "", index
	}
	word := line[index:end]
	if word[0] >= '0' && word[0] <= '9' {
		return "", end
	}
	return word, end
}

func isIdentifierByte(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		return true
	case c >= '0' && c <= '9', c == '_':
		return true
	case c >= 0x80:
		return true
	}
	return false
}

func exported(name string) bool {
	for _, r := range name {
		return unicode.IsUpper(r)
	}
	return false
}

func trimTypeParams(name string) string {
	if bracket := strings.Index(name, "["); bracket >= 0 {
		return strings.TrimSpace(name[:bracket])
	}
	return name
}

func bodyLocals(src *source, from, to int) map[string]bool {
	locals := map[string]bool{}
	block := false

	for i := from; i <= to && i < src.len(); i++ {
		bindLocals(locals, src, i, &block)
	}

	return locals
}

func bindLocals(locals map[string]bool, src *source, i int, block *bool) {
	code := src.codeLine(i)
	trimmedLine := strings.TrimSpace(code)

	switch {
	case trimmedLine == "var (", trimmedLine == "const (":
		*block = true
		return
	case *block && strings.HasPrefix(trimmedLine, ")"):
		*block = false
		return
	case *block:
		spec := trimmedLine
		if eq := indexTop(spec, '='); eq >= 0 {
			spec = spec[:eq]
		}
		for _, part := range splitTop(spec, ',') {
			if fields := strings.Fields(part); len(fields) > 0 && isIdentifier(fields[0]) {
				locals[fields[0]] = true
			}
		}
		return
	}

	if assign := indexTop(code, ':'); assign >= 0 && assign+1 < len(code) && code[assign+1] == '=' {
		for _, name := range splitTop(strings.TrimSpace(code[:assign]), ',') {
			addLocal(locals, name)
		}
	}

	for _, open := range literalParams(code) {
		for _, group := range paramGroups(open) {
			for _, name := range group.Names {
				locals[name] = true
			}
		}
	}

	for _, keyword := range []string{"var ", "const "} {
		if !strings.HasPrefix(trimmedLine, keyword) {
			continue
		}
		spec := strings.TrimPrefix(trimmedLine, keyword)
		if eq := indexTop(spec, '='); eq >= 0 {
			spec = spec[:eq]
		}
		for _, part := range splitTop(spec, ',') {
			if fields := strings.Fields(part); len(fields) > 0 && isIdentifier(fields[0]) {
				locals[fields[0]] = true
			}
		}
	}
}

func addLocal(locals map[string]bool, name string) {
	fields := strings.Fields(strings.TrimSpace(name))
	if len(fields) == 0 {
		return
	}
	if word := fields[len(fields)-1]; isIdentifier(word) {
		locals[word] = true
	}
}

func literalParams(code string) []string {
	var lists []string

	for i := 0; i+5 <= len(code); i++ {
		if code[i:i+4] != "func" {
			continue
		}
		if i > 0 && isIdentifierByte(code[i-1]) {
			continue
		}
		open := i + 4
		for open < len(code) && code[open] == ' ' {
			open++
		}
		if open >= len(code) || code[open] != '(' {
			continue
		}
		close := matchParen(code, open)
		if close < 0 {
			continue
		}
		lists = append(lists, code[open+1:close])
		i = close
	}

	return lists
}
