package docs

import (
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func declaration(decl *model.Declaration) string {
	if source := strings.TrimSpace(decl.Source); source != "" {
		return source
	}

	names := declarationNames(decl)
	if len(names) == 0 {
		return ""
	}

	var out strings.Builder

	if doc := strings.TrimSpace(decl.Doc); doc != "" {
		for _, line := range strings.Split(doc, "\n") {
			if line == "" {
				out.WriteString("//\n")
				continue
			}
			out.WriteString("// " + line + "\n")
		}
	}

	out.WriteString(decl.Kind.String() + " " + strings.Join(names, ", "))
	if decl.Type != "" {
		out.WriteString(" " + decl.Type)
	}

	return out.String()
}

func declarationSummary(decl *model.Declaration) string {
	names := declarationNames(decl)
	if len(names) == 0 {
		return decl.Kind.String()
	}

	return decl.Kind.String() + " " + strings.Join(names, ", ")
}

func declarationNames(decl *model.Declaration) []string {
	if len(decl.Names) > 0 {
		return decl.Names
	}
	if decl.Name != "" {
		return []string{decl.Name}
	}

	return nil
}
