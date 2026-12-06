package docs

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/titpetric/tools/splint/model"
)

func collectExamples(defs model.DefinitionList) map[string]model.DeclarationList {
	result := map[string]model.DeclarationList{}

	for _, def := range defs {
		if !def.Package.TestPackage && !strings.HasSuffix(def.Package.Package, "_test") {
			continue
		}

		importPath := strings.TrimSuffix(def.Package.ImportPath, "_test")
		for _, fn := range def.Funcs {
			if !isExample(fn) {
				continue
			}
			result[importPath] = append(result[importPath], fn)
		}
	}

	for _, items := range result {
		items.Sort()
	}

	return result
}

func isExample(fn *model.Declaration) bool {
	if fn.Kind != model.FuncKind || !fn.IsTestScope() {
		return false
	}
	if fn.Receiver != "" || len(fn.Arguments) > 0 || len(fn.Returns) > 0 {
		return false
	}

	suffix, ok := strings.CutPrefix(fn.Name, "Example")
	if !ok {
		return false
	}
	if suffix == "" {
		return true
	}

	return !unicode.IsLower(rune(suffix[0]))
}

func renderExamples(items model.DeclarationList) string {
	var out strings.Builder

	for _, fn := range items {
		source := exampleSource(fn)
		if source == "" {
			continue
		}

		fmt.Fprintf(&out, "<section name=%q>\n\n", fn.Name)
		fmt.Fprintf(&out, "### `%s`\n\n", fn.Name)

		if doc := strings.TrimSpace(fn.Doc); doc != "" {
			fmt.Fprintf(&out, "%s\n\n", fenceCodeBlocks(doc))
		}

		fmt.Fprintf(&out, "```go\n%s\n```\n\n", source)
		fmt.Fprint(&out, "</section>\n\n")
	}

	if out.Len() == 0 {
		return ""
	}

	return "## Examples\n\n" + out.String()
}

func exampleSource(fn *model.Declaration) string {
	source := strings.TrimSpace(fn.Source)

	for strings.HasPrefix(source, "//") {
		_, rest, ok := strings.Cut(source, "\n")
		if !ok {
			return ""
		}
		source = strings.TrimSpace(rest)
	}

	return source
}
