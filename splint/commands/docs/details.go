package docs

import (
	"fmt"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func details(decl *model.Declaration, source string) string {
	var out strings.Builder

	fmt.Fprintf(&out, "<details>\n<summary><code>%s</code></summary>\n\n", declarationSummary(decl))
	fmt.Fprintf(&out, "```go\n%s\n```\n\n", source)
	fmt.Fprint(&out, "</details>\n\n")

	return out.String()
}
