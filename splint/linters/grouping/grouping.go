package grouping

import (
	"context"
	"fmt"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const Name = "grouping"

const RuleFilename = "filename"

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
		if def.Package.Package == "main" || def.Package.TestPackage {
			continue
		}

		symbols, contained := collect(def)
		metric := results.count(def.Package, len(symbols), contained)

		for _, sym := range symbols {
			expected, total, matched := sym.match()
			if matched {
				continue
			}

			results.add(metric, Result{
				Rule:     RuleFilename,
				Symbol:   sym.String(),
				Position: sym.position,
				Message: fmt.Sprintf("exported %s %q expected in [%s] (total: %d expected filenames)",
					sym.kind, sym.String(), strings.Join(expected, ", "), total),
			})
		}
	}

	return results, nil
}
