package simpleparser

import (
	"path"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func (f *file) scanImports(src *source, line int) int {
	code := src.codeLine(line)

	open := strings.IndexByte(code, '(')
	if open < 0 {
		decl := model.ImportDecl{Line: line + 1, EndLine: line + 1, Doc: docAbove(src, line)}
		if decl.Doc != "" {
			decl.DocLine = docStart(src, line) + 1
		}
		if spec, ok := f.addImport(src, line, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(src.line(line)), "import"))); ok {
			decl.Specs = append(decl.Specs, spec)
			f.ImportDecls = append(f.ImportDecls, decl)
		}
		return line
	}

	end := importBlockEnd(src, line, open)
	decl := model.ImportDecl{Line: line + 1, EndLine: end + 1, Block: true, Doc: docAbove(src, line)}
	if decl.Doc != "" {
		decl.DocLine = docStart(src, line) + 1
	}

	if end == line {
		for _, entry := range between(src, line, open) {
			spec, ok := f.addImport(src, line, entry)
			if !ok {
				continue
			}
			spec.Doc = docAbove(src, line)
			decl.Specs = append(decl.Specs, spec)
		}
		f.ImportDecls = append(f.ImportDecls, decl)
		return line
	}

	blank := false
	consumed := map[int]bool{}

	for i := line + 1; i < end; i++ {
		entry := strings.TrimSpace(src.line(i))
		if entry == "" {
			blank = true
			continue
		}
		if src.isComment(i) {
			continue
		}

		spec, ok := f.addImport(src, i, entry)
		if !ok {
			continue
		}
		spec.Doc = docAbove(src, i)
		for at := docStart(src, i); at < i; at++ {
			consumed[at] = true
		}
		spec.Break = blank && len(decl.Specs) > 0
		blank = false
		decl.Specs = append(decl.Specs, spec)
	}

	decl.Tail = orphanComments(src, line, end, consumed)

	f.ImportDecls = append(f.ImportDecls, decl)
	return end
}

func orphanComments(src *source, line, end int, consumed map[int]bool) string {
	var out []string

	for i := line + 1; i < end; i++ {
		if consumed[i] || !src.isComment(i) {
			continue
		}
		if isDirective(src.line(i)) {
			continue
		}
		out = append(out, trimMarker(src.line(i)))
	}

	return strings.TrimSpace(strings.Join(out, "\n"))
}

func importBlockEnd(src *source, line, open int) int {
	depth := 0

	for i := line; i < src.len(); i++ {
		code := src.codeLine(i)
		from := 0
		if i == line {
			from = open
		}

		for at := from; at < len(code); at++ {
			switch code[at] {
			case '(':
				depth++
			case ')':
				if depth--; depth == 0 {
					return i
				}
			}
		}
	}

	return line
}

func between(src *source, line, open int) []string {
	code := src.codeLine(line)

	close := strings.LastIndexByte(code, ')')
	if close <= open {
		return nil
	}

	raw := src.line(line)
	if close > len(raw) {
		return nil
	}

	var out []string
	for _, entry := range strings.Split(raw[open+1:close], ";") {
		if entry = strings.TrimSpace(entry); entry != "" {
			out = append(out, entry)
		}
	}

	return out
}

func (f *file) addImport(src *source, line int, entry string) (model.ImportSpec, bool) {
	alias, quoted := splitImport(entry)
	if quoted == "" {
		return model.ImportSpec{}, false
	}

	clean := strings.Trim(quoted, `"`)
	name := path.Base(clean)

	literal := quoted
	switch alias {
	case "", name:
	case "_":
		literal = "_ " + quoted
	case ".":
		literal = ". " + quoted
	default:
		literal = alias + " " + quoted
		name = alias
	}

	f.Imports = append(f.Imports, literal)
	if alias != "_" && alias != "." {
		f.aliases[name] = true
	}

	_, comment := src.split(line)
	if comment != "" {
		comment = strings.TrimSpace(trimMarker(comment))
	}

	return model.ImportSpec{
		Name:    alias,
		Path:    clean,
		Comment: comment,
		Line:    line + 1,
	}, true
}

func splitImport(entry string) (alias, quoted string) {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		return "", ""
	}

	if marker := strings.Index(entry, "//"); marker >= 0 {
		entry = strings.TrimSpace(entry[:marker])
	}

	open := strings.Index(entry, `"`)
	if open < 0 {
		return "", ""
	}
	close := strings.LastIndex(entry, `"`)
	if close <= open {
		return "", ""
	}

	return strings.TrimSpace(entry[:open]), entry[open : close+1]
}
