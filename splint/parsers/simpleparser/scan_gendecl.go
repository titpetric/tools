package simpleparser

import (
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func (f *file) scanGenDecl(src *source, line int, kind model.DeclarationKind) int {
	keyword := kind.String()

	entries, end := genDeclEntries(src, line, keyword)
	if len(entries) == 0 {
		return end
	}

	decl := &model.Declaration{
		Kind:   kind,
		File:   src.name,
		Line:   line + 1,
		Doc:    docAbove(src, line),
		Source: src.declText(docStart(src, line), end),
	}
	if start := docStart(src, line); start < line {
		decl.DocLine = start + 1
		decl.DocEndLine = line
	}

	var names []string
	for _, entry := range entries {
		switch kind {
		case model.TypeKind:
			names = append(names, f.readType(decl, src, entry)...)
		default:
			names = append(names, readValue(entry.code)...)
		}
	}
	if len(names) == 0 {
		return end
	}

	decl.Globals = f.declGlobals(src, kind, entries)
	if len(names) == 1 {
		decl.Name = names[0]
	} else {
		decl.Names = names
		if kind == model.TypeKind {
			flattenFieldPaths(decl)
		}
	}

	switch kind {
	case model.TypeKind:
		f.Types = append(f.Types, decl)
	case model.ConstKind:
		f.Consts = append(f.Consts, decl)
	case model.VarKind:
		f.Vars = append(f.Vars, decl)
	}

	return end
}

type entry struct {
	open  int
	close int
	code  string
}

func genDeclEntries(src *source, line int, keyword string) ([]entry, int) {
	code := strings.TrimSpace(src.codeLine(line))

	if !strings.HasSuffix(code, "(") || strings.TrimSpace(strings.TrimSuffix(code, "(")) != keyword {
		body := entryEnd(src, line)
		return []entry{{
			open:  line,
			close: body,
			code:  strings.TrimSpace(strings.TrimPrefix(code, keyword)),
		}}, body
	}

	end := blockEnd(src, line, ')')

	var entries []entry
	for i := line + 1; i < end; i++ {
		text := strings.TrimSpace(src.codeLine(i))
		if text == "" {
			continue
		}
		body := entryEnd(src, i)
		entries = append(entries, entry{open: i, close: body, code: text})
		i = body
	}

	return entries, end
}

func entryEnd(src *source, line int) int {
	if src.rawOpen(line) {
		end := line
		for src.rawOpen(end) && end < src.len()-1 {
			end++
		}
		return end
	}

	code := strings.TrimSpace(src.codeLine(line))
	switch {
	case strings.HasSuffix(code, "{"):
		return bodyEnd(src, line)
	case strings.HasSuffix(code, "("):
		return blockEnd(src, line, ')')
	}

	return line
}

func (f *file) readType(decl *model.Declaration, src *source, in entry) []string {
	name, rest, found := cutTypeName(in.code)
	params := typeParams(name)
	name = trimTypeParams(strings.TrimSpace(name))
	if name == "" {
		return nil
	}
	if !found {
		return []string{name}
	}

	rest = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), "{"))
	rest = strings.TrimPrefix(rest, "= ")

	switch {
	case rest == "struct" || strings.HasPrefix(rest, "struct{"), strings.HasPrefix(rest, "struct "):
		decl.Arguments = append(decl.Arguments, params...)
		decl.Fields = append(decl.Fields, structFields(src, in.open, in.close)...)
	case rest == "interface" || strings.HasPrefix(rest, "interface{"), strings.HasPrefix(rest, "interface "):
		decl.Type = "interface"
		decl.Fields = append(decl.Fields, interfaceMethods(src, in.open, in.close)...)
	default:
		decl.Type = symbolType(rest)
	}

	return []string{name}
}

func flattenFieldPaths(decl *model.Declaration) {
	for _, field := range decl.Fields {
		if dot := strings.Index(field.Path, "."); dot >= 0 {
			field.Path = field.Path[dot+1:]
			continue
		}
		field.Path = ""
	}
}

func readValue(code string) []string {
	head := code
	if eq := indexTop(head, '='); eq >= 0 {
		head = strings.TrimSpace(head[:eq])
	}
	if head == "" {
		return nil
	}

	names := splitTop(head, ',')
	if len(names) == 0 {
		return nil
	}

	last := names[len(names)-1]
	if space := indexTop(last, ' '); space >= 0 {
		names[len(names)-1] = strings.TrimSpace(last[:space])
	}

	out := make([]string, 0, len(names))
	for _, name := range names {
		if name = strings.TrimSpace(name); name != "" {
			out = append(out, name)
		}
	}
	return out
}

func cutTypeName(spec string) (name, rest string, found bool) {
	spec = strings.TrimSpace(spec)

	if open := strings.Index(spec, "["); open > 0 && indexTop(spec[:open], ' ') < 0 {
		if close := matchBracket(spec, open); close > 0 {
			name = spec[:close+1]
			rest = strings.TrimSpace(spec[close+1:])
			return name, rest, rest != ""
		}
	}

	name, rest, found = strings.Cut(spec, " ")
	return name, strings.TrimSpace(rest), found
}

func typeParams(name string) []string {
	open := strings.Index(name, "[")
	if open < 0 || !strings.HasSuffix(strings.TrimSpace(name), "]") {
		return nil
	}

	var params []string
	for _, group := range paramGroups(strings.TrimSuffix(strings.TrimSpace(name)[open+1:], "]")) {
		for _, param := range group.Names {
			params = append(params, param+" "+group.Type)
		}
	}
	return params
}
