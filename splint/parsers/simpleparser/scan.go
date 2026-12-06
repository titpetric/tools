package simpleparser

import (
	"strings"

	"github.com/titpetric/tools/splint/model"
)

type file struct {
	Package string

	Doc     string
	DocLine int

	Imports []string

	ImportDecls model.ImportDeclList

	aliases map[string]bool

	names map[string]bool

	Types  model.DeclarationList
	Consts model.DeclarationList
	Vars   model.DeclarationList
	Funcs  model.DeclarationList
}

func scan(src *source) *file {
	out := &file{aliases: map[string]bool{}, names: declaredNames(src)}

	for i := 0; i < src.len(); i++ {
		code := src.codeLine(i)
		if code == "" || code[0] == ' ' || code[0] == '\t' {
			continue
		}

		switch {
		case strings.HasPrefix(code, "package "):
			out.Package = strings.TrimSpace(strings.TrimPrefix(code, "package "))
			out.Doc = docAbove(src, i)
			if start := docStart(src, i); start < i {
				out.DocLine = start + 1
			}

		case strings.HasPrefix(code, "import "), code == "import(":
			i = out.scanImports(src, i)

		case strings.HasPrefix(code, "func "), strings.HasPrefix(code, "func("):
			i = out.scanFunc(src, i)

		case strings.HasPrefix(code, "type "), code == "type(":
			i = out.scanGenDecl(src, i, model.TypeKind)

		case strings.HasPrefix(code, "const "), code == "const(":
			i = out.scanGenDecl(src, i, model.ConstKind)

		case strings.HasPrefix(code, "var "), code == "var(":
			i = out.scanGenDecl(src, i, model.VarKind)
		}
	}

	return out
}

func blockEnd(src *source, from int, closer byte) int {
	for i := from + 1; i < src.len(); i++ {
		code := strings.TrimRight(src.codeLine(i), " \t")
		if len(code) > 0 && code[0] == closer {
			return i
		}
	}
	return src.len() - 1
}

func docAbove(src *source, line int) string {
	start := docStart(src, line)
	if start == line {
		return ""
	}

	lines := make([]string, 0, line-start)
	for i := start; i < line; i++ {
		text := trimMarker(src.line(i))
		if isDirective(src.line(i)) {
			continue
		}
		lines = append(lines, text)
	}

	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func docStart(src *source, line int) int {
	start := line
	for start > 0 && src.isComment(start-1) {
		start--
	}
	return start
}

func trimMarker(line string) string {
	text := strings.TrimLeft(line, " \t")
	switch {
	case strings.HasPrefix(text, "//"):
		text = text[2:]
		if strings.HasPrefix(text, " ") {
			text = text[1:]
		}
	case strings.HasPrefix(text, "/*"):
		text = strings.TrimSuffix(text[2:], "*/")
		if strings.HasPrefix(text, " ") {
			text = text[1:]
		}
	case strings.HasSuffix(text, "*/"):
		text = strings.TrimSuffix(text, "*/")
	case strings.HasPrefix(text, "*"):
		text = text[1:]
	}
	return strings.TrimRight(text, " \t")
}

func isDirective(line string) bool {
	text := strings.TrimLeft(line, " \t")
	if !strings.HasPrefix(text, "//") {
		return false
	}
	text = text[2:]
	if len(text) < 2 || text[0] == ' ' {
		return false
	}
	if strings.HasPrefix(text, "line ") {
		return true
	}

	colon := strings.Index(text, ":")
	if colon <= 0 || colon+1 >= len(text) {
		return false
	}
	for i := 0; i <= colon+1; i++ {
		if i == colon {
			continue
		}
		if b := text[i]; !(b >= 'a' && b <= 'z' || b >= '0' && b <= '9') {
			return false
		}
	}
	return true
}

func declaredNames(src *source) map[string]bool {
	names := map[string]bool{}

	for i := 0; i < src.len(); i++ {
		code := src.codeLine(i)
		if code == "" || code[0] == ' ' || code[0] == '\t' {
			continue
		}

		switch {
		case strings.HasPrefix(code, "func "), strings.HasPrefix(code, "func("):
			if name := funcName(code); name != "" {
				names[name] = true
			}

		case strings.HasPrefix(code, "type"), strings.HasPrefix(code, "const"), strings.HasPrefix(code, "var"):
			keyword, _, _ := strings.Cut(strings.TrimSpace(code), " ")
			for _, spec := range specsOf(src, i, keyword) {
				for _, name := range specNames(spec, keyword) {
					names[name] = true
				}
			}
		}
	}

	return names
}

func funcName(code string) string {
	rest := strings.TrimSpace(strings.TrimPrefix(code, "func"))
	if rest == "" || rest[0] == '(' {
		return ""
	}

	end := 0
	for end < len(rest) && isIdentifierByte(rest[end]) {
		end++
	}
	if name := rest[:end]; isIdentifier(name) {
		return name
	}
	return ""
}

func specsOf(src *source, line int, keyword string) []string {
	code := strings.TrimSpace(src.codeLine(line))

	if strings.TrimSpace(strings.TrimSuffix(code, "(")) != keyword || !strings.HasSuffix(code, "(") {
		return []string{strings.TrimSpace(strings.TrimPrefix(code, keyword))}
	}

	var specs []string
	end := blockEnd(src, line, ')')
	for i := line + 1; i < end; i++ {
		if entry := strings.TrimSpace(src.codeLine(i)); entry != "" {
			specs = append(specs, entry)
			i = entryEnd(src, i)
		}
	}
	return specs
}

func specNames(spec, keyword string) []string {
	if spec == "" {
		return nil
	}
	if keyword == "type" {
		name, _, _ := cutTypeName(spec)
		if name = trimTypeParams(name); name != "" {
			return []string{name}
		}
		return nil
	}
	return readValue(spec)
}

func bodyEnd(src *source, from int) int {
	return bodyEndFrom(src, from, 0)
}

func bodyEndFrom(src *source, from, column int) int {
	depth := 0

	for i := from; i < src.len(); i++ {
		code := src.codeLine(i)
		if i == from && column > 0 && column < len(code) {
			code = code[column:]
		}
		depth += strings.Count(code, "{") - strings.Count(code, "}")
		if i > from || strings.Contains(code, "{") {
			if depth <= 0 {
				return i
			}
		}
	}

	return src.len() - 1
}

func bodyBrace(header string) int {
	for i := 0; i < len(header); i++ {
		if header[i] != '{' {
			continue
		}
		if opensComposite(header[:i]) {
			if close := matchBrace(header, i); close > i {
				i = close
			}
			continue
		}
		return i
	}
	return -1
}

func resultOpen(header string) bool {
	for i := 0; i < len(header); i++ {
		if header[i] != '{' || !opensComposite(header[:i]) {
			continue
		}
		close := matchBrace(header, i)
		if close < 0 {
			return true
		}
		i = close
	}
	return false
}
