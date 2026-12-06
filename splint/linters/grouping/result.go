package grouping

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
	var symbols, passing, contained int

	for _, path := range r.order {
		metric := r.packages[path]
		symbols += metric.Symbols
		passing += metric.Passing
		contained += metric.SelfContained
		rows = append(rows, []string{
			path,
			strconv.Itoa(metric.Symbols),
			strconv.Itoa(metric.Passing),
			strconv.Itoa(metric.Violations),
			strconv.Itoa(metric.SelfContained),
			percent(metric.Passing, metric.Symbols),
		})
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	return []model.Statistics{model.NewStatistics(
		[]string{"Package", "Symbols", "Passing", "Violations", "Own file", "Share"},
		rows,
		model.HeaderText("Exported symbols and the files they are named for, by package. Own file is the symbols left alone for sitting in a file that compiles by itself."),
		model.FooterText(fmt.Sprintf("%d of %d exported symbols in a file named for them, %s, %d elsewhere, %d left to a file of their own.",
			passing, symbols, percent(passing, symbols), len(r.findings), contained)),
	)}
}

func (r *Results) count(pkg model.Package, symbols, contained int) *Metric {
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

	metric.Symbols += symbols
	metric.Passing += symbols
	metric.SelfContained += contained
	return metric
}

func (r *Results) add(metric *Metric, result Result) {
	r.findings = append(r.findings, result)
	metric.Passing--
	metric.Violations++
}

func percent(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", float64(part)/float64(whole)*100)
}
