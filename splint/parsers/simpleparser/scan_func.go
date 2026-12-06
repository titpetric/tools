package simpleparser

import (
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func (f *file) scanFunc(src *source, line int) int {
	header, end, column := funcHeader(src, line)
	if header == "" {
		return line
	}

	body := end
	if column > 0 {
		body = bodyEndFrom(src, end, column-1)
	}

	decl := parseFuncHeader(header)
	if decl == nil {
		return body
	}

	decl.File = src.name
	decl.Line = line + 1
	decl.Doc = docAbove(src, line)
	if start := docStart(src, line); start < line {
		decl.DocLine = start + 1
		decl.DocEndLine = line
	}
	decl.Source = src.declText(docStart(src, line), body)
	shadowed := localNames(header)
	if column > 0 {
		decl.References = f.references(src, end, column, body, shadowed)
	} else {
		decl.References = f.references(src, end+1, 0, body, shadowed)
	}
	decl.Globals = f.globals(src, line, body, append(shadowed, decl.Name))
	decl.Complexity = complexity(src, line, end+1, body)

	f.Funcs = append(f.Funcs, decl)

	return body
}

func funcHeader(src *source, line int) (string, int, int) {
	if code := src.codeLine(line); balanced(code) && !resultOpen(code) {
		if at := bodyBrace(code); at >= 0 {
			return strings.TrimSpace(code), line, at + 1
		}
		return strings.TrimSpace(code), line, 0
	}

	var (
		header strings.Builder
		depth  int
	)

	for i := line; i < src.len(); i++ {
		code := src.codeLine(i)
		indent := len(code) - len(strings.TrimLeft(code, " \t"))
		start, base, text := header.Len(), indent, strings.TrimSpace(code)

		if i > line {
			end := header.Len()
			if resultOpen(header.String()) {
				header.WriteString("\n")
				text, base = src.line(i), 0
			} else {
				header.WriteString(" ")
			}
			start = end + 1
		}
		header.WriteString(text)

		depth += strings.Count(code, "(") - strings.Count(code, ")")
		if depth > 0 {
			continue
		}

		joined := header.String()
		if resultOpen(joined) {
			continue
		}
		if at := bodyBrace(joined); at >= 0 {
			return strings.TrimSpace(joined), i, at - start + base + 1
		}

		trimmed := strings.TrimSpace(code)
		if strings.HasSuffix(trimmed, ",") {
			continue
		}
		if i > line || strings.Contains(code, ")") {
			return strings.TrimSpace(joined), i, 0
		}
	}

	return strings.TrimSpace(header.String()), src.len() - 1, 0
}

func parseFuncHeader(header string) *model.Declaration {
	rest := strings.TrimSpace(strings.TrimPrefix(header, "func"))

	var receiver string
	if strings.HasPrefix(rest, "(") {
		close := matchParen(rest, 0)
		if close < 0 {
			return nil
		}
		if _, typ := splitParam(rest[1:close]); typ != "" {
			receiver = typ
		} else {
			receiver = strings.TrimSpace(rest[1:close])
		}
		rest = strings.TrimSpace(rest[close+1:])
	}

	open := strings.Index(rest, "(")
	if open < 0 {
		return nil
	}

	name := strings.TrimSpace(rest[:open])
	var typeParams []string
	if bracket := strings.Index(name, "["); bracket >= 0 {
		if close := matchBracket(rest, bracket); close > 0 {
			typeParams = typeParamNames(rest[bracket+1 : close])
		}
		name = strings.TrimSpace(name[:bracket])
	} else if strings.HasSuffix(name, "]") {
		if start := strings.Index(rest[:open], "["); start >= 0 {
			name = strings.TrimSpace(rest[:start])
		}
	}
	if name == "" {
		return nil
	}

	close := matchParen(rest, open)
	if close < 0 {
		return nil
	}

	params := paramGroups(rest[open+1 : close])
	results := resultGroups(trimBody(rest[close+1:]))

	return &model.Declaration{
		Kind:          model.FuncKind,
		Name:          name,
		TypeParams:    typeParams,
		Receiver:      symbolType(receiver),
		Arguments:     groupTypes(params),
		ArgumentCount: groupArity(params),
		Returns:       groupTypes(results),
		Signature:     signature(name, params, results),
	}
}

func typeParamNames(list string) []string {
	var names []string
	for _, group := range paramGroups(list) {
		names = append(names, group.Names...)
	}
	return names
}

func trimBody(results string) string {
	depth := 0

	for i := 0; i < len(results); i++ {
		switch results[i] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case '{':
			if depth > 0 {
				continue
			}
			if opensComposite(results[:i]) {
				if end := matchBrace(results, i); end > 0 {
					i = end
					continue
				}
				return results
			}
			return strings.TrimSpace(results[:i])
		}
	}

	return strings.TrimSpace(results)
}

func opensComposite(before string) bool {
	before = strings.TrimRight(before, " \t")
	return strings.HasSuffix(before, "struct") || strings.HasSuffix(before, "interface")
}

func matchBrace(text string, open int) int {
	depth := 0
	for i := open; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func localNames(header string) []string {
	rest := strings.TrimSpace(strings.TrimPrefix(header, "func"))

	var names []string
	if strings.HasPrefix(rest, "(") {
		if close := matchParen(rest, 0); close > 0 {
			if name, typ := splitParam(rest[1:close]); typ != "" {
				names = append(names, name)
			}
			rest = strings.TrimSpace(rest[close+1:])
		}
	}

	open := strings.Index(rest, "(")
	if open < 0 {
		return names
	}
	close := matchParen(rest, open)
	if close < 0 {
		return names
	}

	for _, group := range paramGroups(rest[open+1 : close]) {
		names = append(names, group.Names...)
	}
	for _, group := range resultGroups(trimBody(rest[close+1:])) {
		names = append(names, group.Names...)
	}

	return names
}

func balanced(code string) bool {
	depth, seen := 0, false

	for i := 0; i < len(code); i++ {
		switch code[i] {
		case '(':
			depth++
			seen = true
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		}
	}

	return seen && depth == 0
}
