package godoc

import (
	"fmt"
	"path"
	"strings"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/model"
)

func unexported(pkg model.Package, decls model.DeclarationList, generated map[string]bool, policy comments.Policy) []Result {
	var results []Result
	for _, decl := range decls {
		if decl.Kind != model.FuncKind || generated[decl.File] || !policy.Includes(decl) {
			continue
		}
		if decl.IsExported() {
			continue
		}
		switch path.Base(decl.File) {
		case "doc.go", "docs.go":
			continue
		}
		doc := strings.TrimSpace(decl.Doc)
		if doc == "" {
			continue
		}
		switch policy.Unexported {
		case comments.UnexportedOneLine:
			if lines := len(comments.ProseLines(doc)); lines > 1 {
				results = append(results, result(pkg, decl, RuleInternals, internalsMessage(lines)))
			}
		case comments.UnexportedDelete:
			results = append(results, result(pkg, decl, RuleInternals, deleteMessage))
		}
	}
	return results
}

func internalsMessage(lines int) string {
	return fmt.Sprintf("godoc runs to %d prose lines on an unexported function; keep the one line a rule from outside the file needs and delete the rest", lines)
}

const deleteMessage = "an unexported function may hold no comment; delete it"
