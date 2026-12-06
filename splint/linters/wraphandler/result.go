package wraphandler

import (
	"fmt"
	"iter"
	"sort"
	"strconv"

	"github.com/titpetric/tools/splint/model"
)

type Result struct {
	Rule string

	Symbol   string
	Position model.Position

	Message string
}

func (r Result) Issue() model.Issue {
	return model.Issue{
		Linter:   Name,
		Rule:     r.Rule,
		Severity: model.SeverityWarn,
		Position: r.Position,
		Symbol:   r.Symbol,
		Message:  r.Message,
	}
}

type Results struct {
	findings []Result
	packages map[string]*Metric
	order    []string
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
	metrics := model.LintMetrics{}
	for path, metric := range r.packages {
		metrics.AddPackage(path, *metric)
	}
	return metrics
}

func (r Results) Statistics() []model.Statistics {
	rows := make([][]string, 0, len(r.order))
	var handlers, wrapped int

	for _, path := range r.order {
		metric := r.packages[path]
		handlers += metric.Handlers
		wrapped += metric.Wrapped
		rows = append(rows, []string{
			path,
			strconv.Itoa(metric.Handlers),
			strconv.Itoa(metric.Wrapped),
			percent(metric.Wrapped, metric.Handlers),
		})
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	return []model.Statistics{model.NewStatistics(
		[]string{"Package", "Handlers", "Wrapped", "Share"},
		rows,
		model.HeaderText("Exported HTTP handlers and the functions behind them, by package."),
		model.FooterText(fmt.Sprintf("%d of %d exported handlers wrapped, %s, %d testable only through a server.",
			wrapped, handlers, percent(wrapped, handlers), len(r.findings))),
	)}
}

func (r *Results) count(pkg model.Package, handlers int) *Metric {
	if r.packages == nil {
		r.packages = map[string]*Metric{}
	}

	path := pkg.ImportPath
	if path == "" {
		path = pkg.Path
	}

	metric, known := r.packages[path]
	if !known {
		metric = &Metric{}
		r.packages[path] = metric
		r.order = append(r.order, path)
	}
	metric.Handlers += handlers
	return metric
}

func (r *Results) add(result Result) {
	r.findings = append(r.findings, result)
}

func percent(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", float64(part)/float64(whole)*100)
}
