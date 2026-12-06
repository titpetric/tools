package analyzer

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func fileFacts(fset *token.FileSet, file *ast.File, source []byte, imports bool) model.File {
	name := shortName(fset.Position(file.Pos()).Filename)
	lines := strings.Split(string(source), "\n")

	facts := model.File{
		Name:      name,
		Lines:     codeLines(fset, file, lines),
		Size:      len(source),
		Generated: ast.IsGenerated(file),
		Test:      strings.HasSuffix(name, "_test.go"),
	}

	if imports {
		facts.Package = file.Name.Name
		facts.Directives = model.HasLineDirectives(lines)
		facts.ImportDecls, facts.Uses, facts.Generated = importFacts(name, source, lines, file)
	}

	return facts
}

func importFacts(name string, source []byte, lines []string, loaded *ast.File) (model.ImportDeclList, []string, bool) {
	fset := token.NewFileSet()

	parsed, err := parser.ParseFile(fset, name, source, parser.ImportsOnly|parser.ParseComments)
	if err != nil {
		return nil, nil, ast.IsGenerated(loaded)
	}

	decls := importDecls(fset, parsed, lines)

	generated := ast.IsGenerated(parsed)

	for _, decl := range decls {
		if !decl.Cgo() {
			continue
		}
		full, err := parser.ParseFile(fset, name, source, parser.ParseComments)
		if err != nil {
			return decls, fileUses(loaded), generated
		}
		return decls, fileUses(full), generated
	}

	return decls, fileUses(loaded), generated
}

func importDecls(fset *token.FileSet, file *ast.File, lines []string) model.ImportDeclList {
	var decls model.ImportDeclList

	for _, node := range file.Decls {
		decl, ok := node.(*ast.GenDecl)
		if !ok || decl.Tok != token.IMPORT {
			continue
		}

		out := model.ImportDecl{
			Line:    fset.Position(decl.TokPos).Line,
			EndLine: fset.Position(decl.End()).Line,
			Block:   decl.Lparen.IsValid(),
			Doc:     commentText(decl.Doc),
		}
		if decl.Doc != nil {
			out.DocLine = fset.Position(decl.Doc.Pos()).Line
		}

		previous := 0
		for _, spec := range decl.Specs {
			imported, ok := spec.(*ast.ImportSpec)
			if !ok {
				continue
			}

			line := fset.Position(imported.Pos()).Line
			path, err := strconv.Unquote(imported.Path.Value)
			if err != nil {
				path = strings.Trim(imported.Path.Value, `"`)
			}

			one := model.ImportSpec{
				Path:    path,
				Doc:     commentText(imported.Doc),
				Comment: commentText(imported.Comment),
				Line:    line,
			}
			if imported.Name != nil {
				one.Name = imported.Name.Name
			}
			if previous > 0 {
				one.Break = blankBetween(lines, previous, line-commentLines(imported.Doc))
			}
			previous = line

			out.Specs = append(out.Specs, one)
		}

		out.Tail = orphanComments(fset, file, decl)
		decls = append(decls, out)
	}

	return decls
}

func orphanComments(fset *token.FileSet, file *ast.File, decl *ast.GenDecl) string {
	if !decl.Lparen.IsValid() {
		return ""
	}

	taken := map[*ast.CommentGroup]bool{decl.Doc: true}
	for _, spec := range decl.Specs {
		imported, ok := spec.(*ast.ImportSpec)
		if !ok {
			continue
		}
		taken[imported.Doc] = true
		taken[imported.Comment] = true
	}

	var out []string
	for _, group := range file.Comments {
		if taken[group] || group.Pos() < decl.Lparen || group.End() > decl.End() {
			continue
		}
		if text := strings.TrimSpace(group.Text()); text != "" {
			out = append(out, text)
		}
	}

	return strings.Join(out, "\n")
}

func commentText(group *ast.CommentGroup) string {
	if group == nil {
		return ""
	}
	return strings.TrimSpace(group.Text())
}

func commentLines(group *ast.CommentGroup) int {
	if group == nil {
		return 0
	}
	return len(group.List)
}

func blankBetween(lines []string, from, to int) bool {
	for line := from + 1; line < to; line++ {
		if blank(lines, line) {
			return true
		}
	}
	return false
}

func fileUses(file *ast.File) []string {
	seen := map[string]bool{}

	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if ident, ok := selector.X.(*ast.Ident); ok {
			seen[ident.Name] = true
		}
		return true
	})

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

func shortName(filename string) string {
	if at := strings.LastIndexByte(filename, '/'); at >= 0 {
		return filename[at+1:]
	}
	return filename
}

func codeLines(fset *token.FileSet, file *ast.File, lines []string) int {
	owned := make(map[int]bool)

	for _, group := range file.Comments {
		from := fset.Position(group.Pos())
		to := fset.Position(group.End())

		if nothingBefore(lines, from.Line, from.Column) {
			owned[from.Line] = true
		}
		for line := from.Line + 1; line < to.Line; line++ {
			owned[line] = true
		}
		if to.Line > from.Line && nothingAfter(lines, to.Line, to.Column) {
			owned[to.Line] = true
		}
	}

	count := 0
	for line := fset.Position(file.Pos()).Line; line <= fset.Position(file.End()).Line; line++ {
		if owned[line] || blank(lines, line) {
			continue
		}
		count++
	}

	return count
}

func nothingBefore(lines []string, line, column int) bool {
	text := lineAt(lines, line)
	if column-1 > len(text) {
		return true
	}
	return strings.TrimSpace(text[:column-1]) == ""
}

func nothingAfter(lines []string, line, column int) bool {
	text := lineAt(lines, line)
	if column-1 >= len(text) {
		return true
	}
	return strings.TrimSpace(text[column-1:]) == ""
}

func blank(lines []string, line int) bool {
	return strings.TrimSpace(lineAt(lines, line)) == ""
}

func lineAt(lines []string, line int) string {
	if line < 1 || line > len(lines) {
		return ""
	}
	return lines[line-1]
}
