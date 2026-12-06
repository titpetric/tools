package filecheck

import (
	"context"
	"fmt"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const Name = "filecheck"

const RuleLong = "long"

const DefaultMaxLines = 400

type Linter struct {
	MaxLines int

	Allow Allowances
}

func New() *Linter {
	return &Linter{MaxLines: DefaultMaxLines}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	results := Results{max: l.MaxLines, tuned: len(l.Allow) > 0}

	for _, def := range root.Packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		for _, file := range def.Files {
			if file.Generated {
				continue
			}

			path := filePath(def.Package, file)
			metric := results.count(path, file)
			if metric == nil {
				continue
			}

			ceiling := l.Allow.MaxLinesFor(path, l.MaxLines)
			if ceiling <= 0 || file.Lines <= ceiling {
				continue
			}

			results.add(metric, Result{
				Rule:     RuleLong,
				Symbol:   file.Name,
				Position: model.Position{Package: def.Package.Package, File: path},
				Message: fmt.Sprintf("file is %d lines of code, over the %d a file doing one thing runs to",
					file.Lines, ceiling),
			})
		}
	}

	return results, nil
}

func filePath(pkg model.Package, file model.File) string {
	dir := strings.TrimPrefix(strings.TrimPrefix(pkg.Path, "."), "/")
	if dir == "" {
		return file.Name
	}
	return dir + "/" + file.Name
}
