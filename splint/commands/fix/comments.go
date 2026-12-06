package fix

import (
	"bytes"
	"go/scanner"
	"go/token"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/model"
)

// CommentFix is a doc comment run to trim or delete, one indexed and inclusive.
type CommentFix struct {
	From int
	To   int
	Mode comments.Unexported
}

// AddComments records the comment rewrites the policy names.
func (p *Plan) AddComments(root *model.DocumentRoot, policy comments.Policy) {
	if root == nil {
		return
	}

	index := map[string]int{}
	for i := range p.Files {
		index[p.Files[i].Path] = i
	}
	fileFix := func(path, name string) *FileFix {
		if i, known := index[path]; known {
			return &p.Files[i]
		}
		p.Files = append(p.Files, FileFix{Path: path, Name: name})
		index[path] = len(p.Files) - 1
		return &p.Files[len(p.Files)-1]
	}

	for _, def := range root.Packages {
		if def.Package.Package == "main" && !policy.DeletesAll() {
			continue
		}
		generated := generatedFiles(def)

		if policy.DeletesAll() {
			for _, file := range def.Files {
				if file.Generated || (file.Test && !policy.Tests) {
					continue
				}
				path := filepath.Join(root.Root, filepath.FromSlash(packageDir(def.Package.Path)), file.Name)
				fileFix(path, name(root, path)).DeleteComments = true
			}
			continue
		}

		for _, decl := range def.Order() {
			if generated[decl.File] || !policy.Includes(decl) {
				continue
			}
			if decl.DocLine == 0 || decl.DocEndLine < decl.DocLine {
				continue
			}

			fix, ok := commentFix(decl, policy)
			if !ok {
				continue
			}
			path := filepath.Join(root.Root, filepath.FromSlash(packageDir(def.Package.Path)), decl.File)
			file := fileFix(path, name(root, path))
			file.CommentFixes = append(file.CommentFixes, fix)
		}
	}

	sort.Slice(p.Files, func(i, j int) bool { return p.Files[i].Path < p.Files[j].Path })
}

// commentFix is the rewrite the policy names for one declaration.
func commentFix(decl *model.Declaration, policy comments.Policy) (CommentFix, bool) {
	if decl.IsExported() {
		if policy.Exported == comments.ExportedGodoc && len(decl.Names) <= 1 && comments.OverBudget(decl) {
			return CommentFix{From: decl.DocLine, To: decl.DocEndLine, Mode: comments.UnexportedOneLine}, true
		}
		return CommentFix{}, false
	}
	return unexportedFix(decl, policy)
}

// unexportedFix is the rewrite for an unexported function or a test function.
func unexportedFix(decl *model.Declaration, policy comments.Policy) (CommentFix, bool) {
	if decl.Kind != model.FuncKind {
		return CommentFix{}, false
	}
	switch path.Base(decl.File) {
	case "doc.go", "docs.go":
		return CommentFix{}, false
	}
	switch policy.Unexported {
	case comments.UnexportedOneLine:
		if len(comments.ProseLines(strings.TrimSpace(decl.Doc))) > 1 {
			return CommentFix{From: decl.DocLine, To: decl.DocEndLine, Mode: comments.UnexportedOneLine}, true
		}
	case comments.UnexportedDelete:
		if strings.TrimSpace(decl.Doc) != "" {
			return CommentFix{From: decl.DocLine, To: decl.DocEndLine, Mode: comments.UnexportedDelete}, true
		}
	}
	return CommentFix{}, false
}

// generatedFiles names the generated files of a definition.
func generatedFiles(def *model.Definition) map[string]bool {
	out := map[string]bool{}
	for _, file := range def.Files {
		if file.Generated {
			out[file.Name] = true
		}
	}
	return out
}

// applyCommentFixes trims or deletes the doc comments in the plan.
func applyCommentFixes(text string, fixes []CommentFix) string {
	lines := strings.Split(text, "\n")

	sort.SliceStable(fixes, func(i, j int) bool { return fixes[i].From > fixes[j].From })
	for _, fix := range fixes {
		from, to := fix.From-1, fix.To
		if from < 0 || to > len(lines) || from >= to {
			continue
		}

		var replacement []string
		switch fix.Mode {
		case comments.UnexportedDelete:
			replacement = keepDirectives(lines[from:to])
		case comments.UnexportedOneLine:
			replacement = trimOneLine(lines[from:to])
		}
		lines = append(lines[:from], append(replacement, lines[to:]...)...)
	}

	return strings.Join(lines, "\n")
}

// trimOneLine keeps the first prose line and the lines that are not prose.
func trimOneLine(lines []string) []string {
	if len(lines) > 0 && strings.HasPrefix(strings.TrimSpace(lines[0]), "/*") {
		return lines
	}

	var out []string
	prose, fenced := false, false
	for _, line := range lines {
		text := commentText(line)
		switch {
		case text == "":
			out = append(out, line)
		case commentIsDirective(line):
			out = append(out, line)
		case indentedExample(text):
			out = append(out, line)
		case fence(text):
			fenced = !fenced
			out = append(out, line)
		case fenced:
			out = append(out, line)
		case !prose:
			prose = true
			out = append(out, line)
		}
	}

	for len(out) > 0 && commentText(out[len(out)-1]) == "" {
		out = out[:len(out)-1]
	}
	return out
}

// keepDirectives drops every comment line but a directive.
func keepDirectives(lines []string) []string {
	var out []string
	for _, line := range lines {
		if commentIsDirective(line) {
			out = append(out, line)
		}
	}
	return out
}

// commentText is a comment line without its marker.
func commentText(line string) string {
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

// indentedExample reports an example a reader sees as code.
func indentedExample(text string) bool {
	return strings.HasPrefix(text, "\t") || strings.HasPrefix(text, "    ")
}

// fence reports a fenced code block marker.
func fence(text string) bool {
	text = strings.TrimSpace(text)
	return strings.HasPrefix(text, "```") || strings.HasPrefix(text, "~~~")
}

// commentIsDirective reports an instruction to a tool.
func commentIsDirective(line string) bool {
	text := strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(text, "//go:"),
		strings.HasPrefix(text, "//line "),
		strings.HasPrefix(text, "//export "),
		strings.HasPrefix(text, "// +build"),
		strings.HasPrefix(text, "/*line "):
		return true
	}
	return false
}

// commentSpan is one comment token and where it sits.
type commentSpan struct {
	start int
	end   int
	line  int
	text  string
}

// scanComments lists the comment tokens of source that may not compile.
func scanComments(src []byte) []commentSpan {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))

	var s scanner.Scanner
	s.Init(file, src, func(token.Position, string) {}, scanner.ScanComments)

	var out []commentSpan
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.COMMENT {
			continue
		}
		at := fset.Position(pos)
		out = append(out, commentSpan{start: at.Offset, end: at.Offset + len(lit), line: at.Line, text: lit})
	}
	return out
}

// deleteOrdinaryComments removes every comment but a directive or a cgo preamble.
func deleteOrdinaryComments(text string) string {
	src := []byte(text)
	spans := scanComments(src)
	preserved := preservedLines(src, spans)

	type deletion struct {
		start int
		end   int
	}
	var deletions []deletion

	for _, span := range spans {
		if preserved[span.line] || commentIsDirective(span.text) {
			continue
		}

		lineStart := bytes.LastIndexByte(src[:span.start], '\n') + 1
		lineEnd := len(src)
		if at := bytes.IndexByte(src[span.end:], '\n'); at >= 0 {
			lineEnd = span.end + at
		}

		before := strings.TrimSpace(string(src[lineStart:span.start]))
		after := strings.TrimSpace(string(src[span.end:lineEnd]))

		switch {
		case before == "" && after == "":
			end := lineEnd
			if end < len(src) {
				end++
			}
			deletions = append(deletions, deletion{lineStart, end})
		case before == "":
			deletions = append(deletions, deletion{lineStart, span.end})
		case after == "":
			deletions = append(deletions, deletion{span.start, lineEnd})
		default:
			deletions = append(deletions, deletion{span.start, span.end})
		}
	}

	sort.Slice(deletions, func(i, j int) bool { return deletions[i].start > deletions[j].start })
	for _, d := range deletions {
		src = append(src[:d.start], src[d.end:]...)
	}
	return string(src)
}

// preservedLines marks the directive lines and the cgo preamble lines.
func preservedLines(src []byte, spans []commentSpan) map[int]bool {
	out := cgoPreambleLines(src, spans)
	for _, span := range spans {
		if !commentIsDirective(span.text) {
			continue
		}
		end := span.line + strings.Count(span.text, "\n")
		for line := span.line; line <= end; line++ {
			out[line] = true
		}
	}
	return out
}

// cgoPreambleLines marks the comment spans directly above import "C".
func cgoPreambleLines(src []byte, spans []commentSpan) map[int]bool {
	out := map[int]bool{}

	importLine := 0
	for i, line := range strings.Split(string(src), "\n") {
		if strings.TrimSpace(line) == `import "C"` {
			importLine = i + 1
			break
		}
	}
	if importLine == 0 {
		return out
	}

	end := importLine - 1
	for changed := true; changed; {
		changed = false
		for _, span := range spans {
			last := span.line + strings.Count(span.text, "\n")
			if last != end {
				continue
			}
			for line := span.line; line <= last; line++ {
				out[line] = true
			}
			end = span.line - 1
			changed = true
		}
	}
	return out
}
