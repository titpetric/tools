package simpleparser

import (
	"slices"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func (f *file) globals(src *source, from, to int, shadowed []string) model.StringSet {
	var found model.StringSet

	locals := map[string]bool{}
	block := false

	record := func(text string) {
		eachIdentifier(text, func(name string) {
			if locals[name] || !f.reaches(name, shadowed) {
				return
			}
			found = add(found, name)
		})
	}

	for i := from; i <= to && i < src.len(); i++ {
		code := src.codeLine(i)

		bindLocals(locals, src, i, &block)

		if typ := fieldLine(code, src.line(i)); typ != "" {
			f.recordSignature(typ, record)
			continue
		}

		record(code)
	}

	return found
}

func fieldLine(code, written string) string {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" || strings.ContainsAny(trimmed, "=(){}:,") {
		return ""
	}

	name, typ, _ := splitField(trimmed, written)
	if name == "" || typ == "" || isKeyword(name) || !isIdentifier(name) {
		return ""
	}
	return typ
}

func (f *file) recordSignature(text string, record func(string)) {
	open := strings.Index(text, "(")
	if open < 0 {
		record(text)
		return
	}

	close := matchParen(text, open)
	if close < 0 {
		record(text)
		return
	}

	record(afterFirstWord(text[:open]))

	for _, group := range paramGroups(text[open+1 : close]) {
		f.recordSignature(group.Type, record)
	}
	for _, group := range resultGroups(strings.TrimSpace(text[close+1:])) {
		f.recordSignature(group.Type, record)
	}
}

func afterFirstWord(head string) string {
	head = strings.TrimSpace(head)

	end := 0
	for end < len(head) && isIdentifierByte(head[end]) {
		end++
	}
	return strings.TrimSpace(head[end:])
}

func (f *file) declGlobals(src *source, kind model.DeclarationKind, entries []entry) model.StringSet {
	var found model.StringSet

	record := func(text string) {
		eachIdentifier(text, func(name string) {
			if !f.reaches(name, nil) {
				return
			}
			found = add(found, name)
		})
	}

	read := record
	if kind == model.TypeKind {
		read = func(text string) { f.recordSignature(text, record) }
	}

	for _, in := range entries {
		read(in.code)

		for i := in.open + 1; i <= in.close && i < src.len(); i++ {
			code := strings.TrimSpace(src.codeLine(i))
			if code == "" {
				continue
			}
			if typ := fieldLine(code, src.line(i)); typ != "" {
				read(typ)
				continue
			}
			read(code)
		}
	}

	return found
}

func (f *file) reaches(name string, shadowed []string) bool {
	return !f.names[name] && !predeclared[name] && !slices.Contains(shadowed, name)
}

func add(set model.StringSet, name string) model.StringSet {
	if _, seen := set[name]; seen {
		return set
	}
	if set == nil {
		set = model.NewStringSet()
	}
	set.Add(name)
	return set
}

func eachIdentifier(line string, fn func(name string)) {
	for i := 0; i < len(line); i++ {
		if !isIdentifierByte(line[i]) {
			continue
		}

		start := i
		for i < len(line) && isIdentifierByte(line[i]) {
			i++
		}

		name := line[start:i]
		if name[0] >= '0' && name[0] <= '9' {
			continue
		}
		if start > 0 && line[start-1] == '.' && !ellipsis(line, start-1) {
			continue
		}
		if i < len(line) && line[i] == '.' && !ellipsis(line, i) {
			continue
		}
		if compositeKey(line, start, i) {
			continue
		}

		fn(name)
	}
}

func ellipsis(line string, at int) bool {
	for start := at - 2; start <= at; start++ {
		if start >= 0 && start+3 <= len(line) && line[start:start+3] == "..." {
			return true
		}
	}
	return false
}

func compositeKey(line string, start, end int) bool {
	at := end
	for at < len(line) && line[at] == ' ' {
		at++
	}
	if at >= len(line) || line[at] != ':' {
		return false
	}
	if at+1 < len(line) && line[at+1] == '=' {
		return false
	}

	for start > 0 {
		start--
		switch line[start] {
		case ' ', '\t':
			continue
		case '{', ',':
			return true
		}
		return false
	}

	return true
}

var predeclared = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true,
	"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
	"func": true, "go": true, "goto": true, "if": true, "import": true,
	"interface": true, "map": true, "package": true, "range": true, "return": true,
	"select": true, "struct": true, "switch": true, "type": true, "var": true,

	"any": true, "bool": true, "byte": true, "comparable": true, "complex64": true,
	"complex128": true, "error": true, "float32": true, "float64": true, "int": true,
	"int8": true, "int16": true, "int32": true, "int64": true, "rune": true,
	"string": true, "uint": true, "uint8": true, "uint16": true, "uint32": true,
	"uint64": true, "uintptr": true,

	"append": true, "cap": true, "clear": true, "close": true, "complex": true,
	"copy": true, "delete": true, "imag": true, "len": true, "make": true,
	"max": true, "min": true, "new": true, "panic": true, "print": true,
	"println": true, "real": true, "recover": true,

	"false": true, "iota": true, "nil": true, "true": true, "_": true,
}
