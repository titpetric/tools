package coverage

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
	var exported, covered, constructors int

	for _, path := range r.order {
		metric := r.packages[path]
		exported += metric.Exported
		covered += metric.Covered
		constructors += metric.Constructors
		rows = append(rows, []string{
			path,
			strconv.Itoa(metric.Exported),
			strconv.Itoa(metric.Covered),
			percent(metric.Covered, metric.Exported),
			strconv.Itoa(metric.Constructors),
		})
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	return []model.Statistics{model.NewStatistics(
		[]string{"Package", "Exported", "Covered", "Share", "Constructors"},
		rows,
		model.HeaderText("Every exported symbol and the test that reaches it, by package."),
		model.FooterText(fmt.Sprintf("%d of %d exported symbols are reached by a test, %s, and %d of the total are constructors.",
			covered, exported, percent(covered, exported), constructors)),
	)}
}

func (r *Results) count(pkg model.Package, exported, covered, constructors int) *Metric {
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
	metric.Exported += exported
	metric.Covered += covered
	metric.Constructors += constructors
	return metric
}

func (r *Results) add(metric *Metric, result Result) {
	r.findings = append(r.findings, result)
	metric.Uncovered++
}

func percent(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", float64(part)/float64(whole)*100)
}
