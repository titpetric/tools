package integration

import (
	"fmt"
	"iter"
	"sort"
	"strconv"

	"github.com/titpetric/tools/splint/model"
)

type Result struct {
	Rule     string
	Severity model.Severity

	Symbol   string
	Position model.Position

	Reason string

	Message string
}

func (r Result) Issue() model.Issue {
	issue := model.Issue{
		Linter:   Name,
		Rule:     r.Rule,
		Severity: r.Severity,
		Position: r.Position,
		Symbol:   r.Symbol,
		Message:  r.Message,
	}
	if r.Reason != "" {
		issue.Attrs = map[string]string{"reason": r.Reason}
	}
	return issue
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
	var tests, crossing, integration int

	for _, path := range r.order {
		metric := r.packages[path]
		if metric.Tests == 0 && metric.Integration == 0 {
			continue
		}
		tests += metric.Tests
		crossing += metric.Crossing
		integration += metric.Integration
		rows = append(rows, []string{
			path,
			strconv.Itoa(metric.Tests),
			strconv.Itoa(metric.Crossing),
			strconv.Itoa(metric.Integration),
		})
	}
	if len(rows) == 0 {
		return nil
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	return []model.Statistics{model.NewStatistics(
		[]string{"Package", "Tests", "Crossing", "Integration files"},
		rows,
		model.HeaderText("Tests a plain go test runs, the ones crossing a process boundary, and the files behind the tag, by package."),
		model.FooterText(fmt.Sprintf("%d of %d tests cross a process boundary outside the tag, %d files behind it.",
			crossing, tests, integration)),
	)}
}

func (r *Results) count(pkg model.Package) *Metric {
	if r.packages == nil {
		r.packages = map[string]*Metric{}
	}

	path := pkg.Path
	metric, known := r.packages[path]
	if !known {
		metric = &Metric{}
		r.packages[path] = metric
		r.order = append(r.order, path)
	}
	return metric
}

func (r *Results) add(result Result) {
	r.findings = append(r.findings, result)
}
