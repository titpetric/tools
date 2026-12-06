package visibility

import (
	"context"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const Name = "visibility"

type Linter struct{}

func New() *Linter {
	return &Linter{}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	var results Results

	for _, def := range root.Packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if skip(def) {
			continue
		}
		count(results.count(def), def)
	}

	return results, nil
}

func skip(def *model.Definition) bool {
	if def.Package.Package == "main" || def.Package.TestPackage {
		return true
	}
	if internalPath(def.Package.ImportPath) || internalPath(def.Package.Path) {
		return true
	}
	return len(def.Files.Filter(measured)) == 0
}

func internalPath(path string) bool {
	for _, element := range strings.Split(path, "/") {
		if element == "internal" {
			return true
		}
	}
	return false
}

func count(metric *Metric, def *model.Definition) {
	for _, decl := range def.Types {
		if !shipped(def, decl) {
			continue
		}
		if decl.IsExported() {
			metric.ExportedTypes++
			continue
		}
		metric.InternalTypes++
	}

	for _, decl := range def.Funcs {
		if !shipped(def, decl) {
			continue
		}
		lines := bodyLines(decl)
		metric.Lines += lines

		if decl.IsExported() {
			metric.ExportedFuncs++
			continue
		}
		metric.InternalFuncs++
		metric.InternalLines += lines
	}
}

func bodyLines(decl *model.Declaration) int {
	if decl.Complexity == nil {
		return 0
	}
	return decl.Complexity.Lines
}

func measured(file model.File) bool {
	return !file.Test && !file.Generated
}

func shipped(def *model.Definition, decl *model.Declaration) bool {
	if decl.IsTestScope() {
		return false
	}
	file, known := def.Files.Find(decl.File)
	return !known || !file.Generated
}
