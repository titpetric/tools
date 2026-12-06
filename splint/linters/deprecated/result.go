package deprecated

import (
	"iter"

	"github.com/titpetric/tools/splint/model"
)

type Result struct {
	Symbol   string
	Position model.Position

	Message string
}

func (r Result) Issue() model.Issue {
	return model.Issue{
		Linter:   Name,
		Rule:     RuleUse,
		Severity: model.SeverityError,
		Position: r.Position,
		Symbol:   r.Symbol,
		Message:  r.Message,
	}
}

type Results struct {
	findings []Result
}

func (r Results) Linter() string {
	return Name
}

func (r Results) Len() int {
	return len(r.findings)
}

func (r Results) All() iter.Seq[model.Issue] {
	return func(yield func(model.Issue) bool) {
		for _, result := range r.findings {
			if !yield(result.Issue()) {
				return
			}
		}
	}
}

func (r Results) Metrics() model.LintMetrics {
	return model.LintMetrics{}
}

func (r Results) Statistics() []model.Statistics {
	return nil
}

func (r *Results) add(result Result) {
	r.findings = append(r.findings, result)
}
