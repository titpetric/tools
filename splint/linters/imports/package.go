package imports

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

// RulePackage is a package clause that names no directory of the tree, which a move left behind.
const RulePackage = "package"

// packageClause reports every file whose package clause names no directory of the tree.
func (l *Linter) packageClause(results *Results, metric *Metric, root *model.DocumentRoot, def *model.Definition) {
	dir := packageName(def, root)

	for _, file := range def.Files {
		if file.Generated {
			continue
		}
		target, ok := model.PackageTarget(dir, file.Package, file.Test)
		if !ok {
			continue
		}

		results.add(metric, Result{
			Rule:     RulePackage,
			Severity: model.SeverityError,
			Position: model.Position{Package: def.Package.Package, File: filePath(def, file.Name)},
			Symbol:   file.Package,
			Message:  fmt.Sprintf("package %q in directory %q should be %q", file.Package, dir, target),
			Fixable:  true,
		})
	}
}

// packageName is the directory a package sits in, or the module root's name for the root package.
func packageName(def *model.Definition, root *model.DocumentRoot) string {
	dir := strings.TrimPrefix(strings.TrimPrefix(def.Package.Path, "."), "/")
	if dir == "" {
		return filepath.Base(root.Root)
	}
	return filepath.Base(dir)
}
