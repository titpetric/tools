package fix

import (
	"go/parser"
	"go/token"
	"path/filepath"

	"github.com/titpetric/tools/splint/model"
)

// PackageFix is a package clause rewrite, from the name a file writes to the one its directory answers to.
type PackageFix struct {
	From string
	To   string
}

// packageFixFor returns the package clause rewrite a file needs, or nil for one that needs none.
func packageFixFor(path string, file model.File) *PackageFix {
	target, ok := model.PackageTarget(filepath.Base(filepath.Dir(path)), file.Package, file.Test)
	if !ok {
		return nil
	}
	return &PackageFix{From: file.Package, To: target}
}

// renamePackageClause rewrites the name in a file's package clause alone, leaving a comment after the clause in place.
func renamePackageClause(text string, fix PackageFix) (string, bool) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", text, parser.PackageClauseOnly)
	if err != nil || file.Name == nil || file.Name.Name != fix.From {
		return text, false
	}

	offset := fset.Position(file.Name.Pos()).Offset
	if offset < 0 || offset+len(fix.From) > len(text) || text[offset:offset+len(fix.From)] != fix.From {
		return text, false
	}

	return text[:offset] + fix.To + text[offset+len(fix.From):], true
}
