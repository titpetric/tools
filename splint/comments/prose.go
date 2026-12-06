package comments

import (
	"path"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

// ProseLines returns the prose lines of a doc comment, blanks and indented examples out.
func ProseLines(doc string) []string {
	var lines []string
	for _, line := range strings.Split(doc, "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "    ") {
			continue
		}
		lines = append(lines, strings.TrimRight(line, " \t"))
	}
	return lines
}

// DocBudget returns how many prose lines a declaration's doc comment may run to.
func DocBudget(decl *model.Declaration, brevity bool) int {
	if decl.Complexity == nil || decl.Complexity.Lines == 0 {
		return 0
	}
	switch path.Base(decl.File) {
	case "doc.go", "docs.go":
		return 0
	}
	if brevity {
		return 1
	}
	return 1 + decl.Complexity.Blocks
}

// OverBudget reports a doc comment past the one-line budget.
func OverBudget(decl *model.Declaration) bool {
	budget := DocBudget(decl, true)
	return budget > 0 && len(ProseLines(strings.TrimSpace(decl.Doc))) > budget
}
