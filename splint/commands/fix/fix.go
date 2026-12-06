package fix

import (
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/importfmt"
	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/resolve"
)

type Edit struct {
	Line    int
	EndLine int
	Text    string
}

type FileFix struct {
	Path string
	Name string

	Edits []Edit

	CommentFixes []CommentFix

	DeleteComments bool

	Package *PackageFix

	Added   []string
	Removed []string
}

type Skip struct {
	Name string

	Unresolved []importfmt.Unresolved
}

type Plan struct {
	Files []FileFix

	Skipped []Skip
}

func (p *Plan) Len() int {
	return len(p.Files)
}

func Build(root *model.DocumentRoot, opts importfmt.Options, aliases map[string]string) *Plan {
	plan := &Plan{}
	if root == nil {
		return plan
	}

	index := resolve.New(root, aliases)
	seen := map[string]bool{}

	for _, def := range root.Packages {
		decisions := importfmt.Decide(root, def, index, opts)

		for _, file := range def.Files {
			if file.Generated {
				continue
			}

			path := filepath.Join(root.Root, filepath.FromSlash(packageDir(def.Package.Path)), file.Name)
			if seen[path] {
				continue
			}

			clause := packageFixFor(path, file)
			decision, known := decisions[file.Name]
			if !known && clause == nil {
				continue
			}
			seen[path] = true

			if !known {
				plan.Files = append(plan.Files, FileFix{Path: path, Name: name(root, path), Package: clause})
				continue
			}

			settled := !decision.Changed(file.ImportDecls)

			if !decision.Sound() {
				plan.Skipped = append(plan.Skipped, Skip{
					Name:       name(root, path),
					Unresolved: decision.Unresolved,
				})
				if clause != nil {
					plan.Files = append(plan.Files, FileFix{Path: path, Name: name(root, path), Package: clause})
				}
				continue
			}

			fix := FileFix{Path: path, Name: name(root, path), Package: clause}
			if !settled {
				added, removed := slices.Clone(decision.Added), slices.Clone(decision.Removed)
				for _, move := range decision.Moved {
					added = append(added, move.To)
					removed = append(removed, move.From)
				}

				fix.Edits = edits(file.ImportDecls.Free(), decision.Text())
				fix.Added = literals(added)
				fix.Removed = literals(removed)
			}
			plan.Files = append(plan.Files, fix)
		}
	}

	sort.Slice(plan.Files, func(i, j int) bool { return plan.Files[i].Path < plan.Files[j].Path })
	sort.Slice(plan.Skipped, func(i, j int) bool { return plan.Skipped[i].Name < plan.Skipped[j].Name })

	return plan
}

func edits(decls model.ImportDeclList, text string) []Edit {
	if len(decls) == 0 {
		if text == "" {
			return nil
		}
		return []Edit{{Text: text}}
	}

	out := make([]Edit, 0, len(decls))
	out = append(out, Edit{Line: decls[0].Line, EndLine: decls[0].EndLine, Text: text})

	for _, decl := range decls[1:] {
		from := decl.Line
		if decl.DocLine > 0 && decl.DocLine < from {
			from = decl.DocLine
		}
		out = append(out, Edit{Line: from, EndLine: decl.EndLine})
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Line < out[j].Line })

	return out
}

func literals(specs []model.ImportSpec) []string {
	if len(specs) == 0 {
		return nil
	}
	out := make([]string, 0, len(specs))
	for _, spec := range specs {
		out = append(out, spec.Literal())
	}
	return out
}

func packageDir(path string) string {
	return strings.TrimPrefix(strings.TrimPrefix(path, "."), "/")
}

func name(root *model.DocumentRoot, path string) string {
	relative, err := filepath.Rel(root.Root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(relative)
}

func Apply(plan *Plan) (rewritten, formatted []string, err error) {
	for _, file := range plan.Files {
		wrote, err := applyFile(file)
		if err != nil {
			return rewritten, formatted, err
		}
		if !wrote {
			continue
		}
		if len(file.Edits) > 0 || file.Package != nil || len(file.CommentFixes) > 0 || file.DeleteComments {
			rewritten = append(rewritten, file.Name)
			continue
		}
		formatted = append(formatted, file.Name)
	}

	return rewritten, formatted, nil
}

func applyFile(file FileFix) (bool, error) {
	data, err := os.ReadFile(file.Path)
	if err != nil {
		return false, err
	}

	info, err := os.Stat(file.Path)
	if err != nil {
		return false, err
	}

	text := string(data)

	crlf := strings.Contains(text, "\r\n")
	if crlf {
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}

	out := text
	if len(file.CommentFixes) > 0 {
		out = applyCommentFixes(out, file.CommentFixes)
	}
	if file.Package != nil {
		renamed, ok := renamePackageClause(out, *file.Package)
		if ok {
			out = renamed
		}
	}
	if len(file.Edits) > 0 {
		spliced, ok := Splice(out, file.Edits)
		if !ok {
			return false, nil
		}
		out = spliced
	}
	if file.DeleteComments {
		out = deleteOrdinaryComments(out)
	}
	out = formatted(out)

	if out == text {
		return false, nil
	}
	if crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}

	return true, write(file.Path, []byte(out), info.Mode().Perm())
}

func formatted(text string) string {
	out, err := format.Source([]byte(text))
	if err != nil {
		return text
	}
	return string(out)
}

func Splice(text string, edits []Edit) (string, bool) {
	lines := strings.Split(text, "\n")

	for i := len(edits) - 1; i >= 0; i-- {
		edit := edits[i]

		if edit.Line == 0 {
			lines = insert(lines, edit.Text)
			continue
		}

		from, to := edit.Line-1, edit.EndLine
		if from < 0 || to > len(lines) || from >= to {
			return text, false
		}
		if !importRange(lines[from:to]) {
			return text, false
		}

		var replacement []string
		if edit.Text != "" {
			replacement = strings.Split(edit.Text, "\n")
		} else if to < len(lines) && strings.TrimSpace(lines[to]) == "" {
			to++
		}

		lines = append(lines[:from], append(replacement, lines[to:]...)...)
	}

	return strings.Join(lines, "\n"), true
}

func importRange(lines []string) bool {
	if len(lines) == 0 {
		return false
	}

	at := 0
	for at < len(lines) {
		first := strings.TrimSpace(lines[at])
		if first != "" && !strings.HasPrefix(first, "//") && !strings.HasPrefix(first, "/*") {
			break
		}
		at++
	}
	if at >= len(lines) {
		return false
	}
	if !strings.HasPrefix(strings.TrimSpace(lines[at]), "import") {
		return false
	}
	if at == len(lines)-1 {
		return true
	}

	return strings.HasPrefix(strings.TrimSpace(lines[len(lines)-1]), ")")
}

func insert(lines []string, text string) []string {
	for i, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "package ") {
			continue
		}

		at := i + 1
		block := append([]string{""}, strings.Split(text, "\n")...)
		return append(lines[:at], append(block, lines[at:]...)...)
	}

	return lines
}

func write(path string, data []byte, mode os.FileMode) error {
	temp := path + ".splint-tmp"

	if err := os.WriteFile(temp, data, mode); err != nil {
		return err
	}
	if err := os.Rename(temp, path); err != nil {
		os.Remove(temp)
		return err
	}

	return nil
}
