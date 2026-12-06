package selfcontained

import (
	"context"

	"github.com/titpetric/tools/splint/filescope"
	"github.com/titpetric/tools/splint/model"
)

const Name = "selfcontained"

type Linter struct{}

func New() *Linter {
	return &Linter{}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	results := &Results{}

	for _, dir := range directories(root) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		measure(results, dir)
	}

	return *results, nil
}

type directory struct {
	path       string
	importPath string

	defs []*model.Definition
}

func directories(root *model.DocumentRoot) []*directory {
	var out []*directory
	at := map[string]*directory{}

	for _, def := range root.Packages {
		dir, known := at[def.Package.Path]
		if !known {
			dir = &directory{path: def.Package.Path, importPath: def.Package.ImportPath}
			at[def.Package.Path] = dir
			out = append(out, dir)
		}
		if len(def.Package.ImportPath) < len(dir.importPath) {
			dir.importPath = def.Package.ImportPath
		}
		dir.defs = append(dir.defs, def)
	}

	return out
}

func measure(results *Results, dir *directory) {
	files := readable(dir)
	if code(files) < 2 {
		return
	}

	scope := filescope.New(dir.defs)
	pkg := results.pkg(dir.importPath)

	for _, def := range dir.defs {
		for _, file := range def.Files {
			if _, known := files[file.Name]; known {
				results.file(pkg, at(def.Package, file.Name), file)
			}
		}
	}

	for _, def := range dir.defs {
		for _, decl := range def.DeclarationList() {
			file, known := files[decl.File]
			if !known {
				continue
			}

			metric := results.file(pkg, at(def.Package, decl.File), file)
			metric.Symbols++

			reaches := scope.Coupled(decl)
			if reaches {
				metric.Coupled++
			}

			switch decl.Kind {
			case model.TypeKind:
				metric.Types++
				if !reaches {
					metric.TypesSelf++
				}
			case model.FuncKind:
				metric.Funcs++
				if !reaches {
					metric.FuncsSelf++
				}
			}
		}
	}
}

func at(pkg model.Package, name string) model.Position {
	position := (&model.Declaration{File: name}).Position(pkg)
	position.Line = 0
	return position
}

func readable(dir *directory) map[string]model.File {
	out := map[string]model.File{}

	for _, def := range dir.defs {
		for _, file := range def.Files {
			if file.Generated {
				continue
			}
			out[file.Name] = file
		}
	}

	return out
}

func code(files map[string]model.File) int {
	count := 0
	for _, file := range files {
		if !file.Test {
			count++
		}
	}
	return count
}
