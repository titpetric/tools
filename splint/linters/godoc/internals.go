package godoc

import (
	"fmt"
	"path"
	"strings"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/model"
)

// unexported reports the comments on unexported functions the policy covers.
func unexported(pkg model.Package, decls model.DeclarationList, generated map[string]bool, policy comments.Policy) []Result {
	var results []Result
	for _, decl := range decls {
		if decl.Kind != model.FuncKind || generated[decl.File] || !policy.Includes(decl) {
			continue
		}
		if decl.IsExported() && !decl.IsTestScope() {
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

// internalsMessage names the prose over the one line an unexported function keeps.
func internalsMessage(lines int) string {
	return fmt.Sprintf("godoc runs to %d prose lines on an unexported function; keep the one line a rule from outside the file needs and delete the rest", lines)
}

// deleteMessage is the finding for a comment the policy forbids.
const deleteMessage = "an unexported function may hold no comment; delete it"
