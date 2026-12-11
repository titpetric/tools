package godoc

import (
	"strings"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/model"
)

func noneResults(pkg model.Package, decls model.DeclarationList, generated map[string]bool) []Result {
	var results []Result
	for _, decl := range decls {
		if generated[decl.File] {
			continue
		}
		if strings.TrimSpace(decl.Doc) == "" {
			continue
		}
		results = append(results, result(pkg, decl, RuleNone, "comments are not allowed in this tree; delete it"))
	}
	return results
}

func noneFileResults(pkg model.Package, def *model.Definition, generated map[string]bool) []Result {
	var results []Result

	if def.Doc != "" && def.DocLine > 0 && def.DocFile != "" && !generated[def.DocFile] {
		results = append(results, commentResult(pkg, def.DocFile, def.DocLine, model.CommentKind, pkg.Package))
	}

	for _, file := range def.Files {
		if generated[file.Name] {
			continue
		}
		for _, decl := range file.ImportDecls {
			if strings.TrimSpace(decl.Doc) == "" || decl.DocLine == 0 {
				continue
			}
			results = append(results, commentResult(pkg, file.Name, decl.DocLine, model.ImportKind, "import"))
		}
	}

	return results
}

func commentResult(pkg model.Package, file string, line int, kind model.DeclarationKind, symbol string) Result {
	dir := strings.TrimPrefix(strings.TrimPrefix(pkg.Path, "."), "/")
	if dir != "" {
		file = dir + "/" + file
	}
	return Result{
		Rule:     RuleNone,
		Symbol:   symbol,
		Kind:     kind,
		Position: model.Position{Package: pkg.Package, File: file, Line: line},
		Message:  "comments are not allowed in this tree; delete it",
	}
}

func testFileResults(pkg model.Package, decls model.DeclarationList, generated map[string]bool) []Result {
	var results []Result
	for _, decl := range decls {
		if !decl.IsTestScope() || generated[decl.File] || strings.TrimSpace(decl.Doc) == "" {
			continue
		}
		results = append(results, result(pkg, decl, RuleNone, "comments are not allowed in a test file; delete it"))
	}
	return results
}

func markdownResults(pkg model.Package, decls model.DeclarationList, generated map[string]bool, policy comments.Policy) []Result {
	var results []Result
	for _, block := range blocks(decls, generated, policy) {
		documented := strings.TrimSpace(block[0].Doc) != ""
		for _, decl := range block {
			if strings.TrimSpace(decl.Doc) == "" {
				if !documented {
					results = append(results, result(pkg, decl, RuleMissing, "exported symbol lacks a godoc comment"))
				}
				continue
			}
			issues := comments.CanonicalMarkdown(decl.Doc)
			if len(issues) == 0 {
				continue
			}
			if len(issues) > 3 {
				issues = issues[:3]
			}
			results = append(results, result(pkg, decl, RuleMarkdown, strings.Join(issues, "; ")))
		}
	}
	return results
}
