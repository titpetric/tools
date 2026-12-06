package model

import (
	"context"
	"iter"
)

type Linter interface {
	Name() string

	Lint(ctx context.Context, root *DocumentRoot) (LintReport, error)
}

type LintReport interface {
	Linter() string

	Len() int

	All() iter.Seq[Issue]

	Metrics() LintMetrics

	Statistics() []Statistics
}

func Issues(report LintReport) []Issue {
	if report == nil {
		return nil
	}
	issues := make([]Issue, 0, report.Len())
	for issue := range report.All() {
		issues = append(issues, issue)
	}
	return issues
}
