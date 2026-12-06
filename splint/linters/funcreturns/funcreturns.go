package funcreturns

import (
	"context"
	"fmt"

	"github.com/titpetric/tools/splint/model"
)

const Name = "func-returns"

const RuleOrder = "order"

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

		var considered model.DeclarationList
		for _, decl := range def.Funcs {
			if !decl.IsTestScope() && len(decl.Returns) >= 2 {
				considered = append(considered, decl)
			}
		}

		metric := results.count(def.Package, len(def.Funcs), len(considered))
		for _, decl := range considered {
			expected := expectedOrder(decl.Returns)
			if sameOrder(decl.Returns, expected) {
				results.pass(metric, 1)
				continue
			}
			results.add(metric, Result{
				Rule:     RuleOrder,
				Symbol:   decl.Symbol(),
				Returns:  decl.Returns,
				Expected: expected,
				Position: decl.Position(def.Package),
				Message:  fmt.Sprintf("returns read %v and should read %v", decl.Returns, expected),
			})
		}
	}

	return results, nil
}

func expectedOrder(returns []string) []string {
	var normal []string
	var bools []string
	var errs []string

	for _, ret := range returns {
		switch ret {
		case "error":
			errs = append(errs, ret)
		case "bool":
			bools = append(bools, ret)
		default:
			normal = append(normal, ret)
		}
	}

	result := make([]string, 0, len(returns))
	result = append(result, normal...)
	result = append(result, bools...)
	result = append(result, errs...)
	return result
}

func sameOrder(returns, expected []string) bool {
	if len(returns) != len(expected) {
		return false
	}
	for i := range returns {
		if returns[i] != expected[i] {
			return false
		}
	}
	return true
}
