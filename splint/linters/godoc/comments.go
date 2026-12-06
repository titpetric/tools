package godoc

import (
	"strings"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/model"
)

// noneResults reports every doc comment the policy covers when a tree allows none.
func noneResults(pkg model.Package, decls model.DeclarationList, generated map[string]bool, policy comments.Policy) []Result {
	var results []Result
	for _, decl := range decls {
		if generated[decl.File] || !policy.Includes(decl) {
			continue
		}
		if strings.TrimSpace(decl.Doc) == "" {
			continue
		}
		results = append(results, result(pkg, decl, RuleNone, "comments are not allowed in this tree; delete it"))
	}
	return results
}

// markdownResults reports an exported doc comment that is not canonical markdown.
func markdownResults(pkg model.Package, decls model.DeclarationList, generated map[string]bool) []Result {
	var results []Result
	for _, block := range blocks(decls, generated) {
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
