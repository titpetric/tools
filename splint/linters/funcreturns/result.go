package funcreturns

import (
	"fmt"
	"iter"
	"sort"
	"strconv"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

type Result struct {
	Rule string

	Symbol   string
	Returns  []string
	Expected []string

	Position model.Position
	Message  string
}

func (r Result) Issue() model.Issue {
	return model.Issue{
		Linter:   Name,
		Rule:     r.Rule,
		Severity: model.SeverityWarn,
		Position: r.Position,
		Symbol:   r.Symbol,
		Message:  r.Message,
		Attrs: map[string]string{
			"returns":  strings.Join(r.Returns, ", "),
			"expected": strings.Join(r.Expected, ", "),
		},
	}
}

const HeaderLine = "Return order of every func returning more than one value, by package."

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
	var funcs, considered, passing int

	for _, path := range r.order {
		metric := r.packages[path]
		funcs += metric.Funcs
		considered += metric.Considered
		passing += metric.Passing
		rows = append(rows, []string{
			path,
			strconv.Itoa(metric.Funcs),
			strconv.Itoa(metric.Considered),
			strconv.Itoa(metric.Passing),
			percent(metric.Passing, metric.Considered),
		})
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	return []model.Statistics{model.NewStatistics(
		[]string{"Package", "Funcs", "Considered", "Passing", "Share"},
		rows,
		model.HeaderText(HeaderLine),
		model.FooterText(fmt.Sprintf("%d of %d funcs considered, %d passing, %s, %s.",
			considered, funcs, passing, percent(passing, considered), plural(len(r.findings), "issue", "issues"))),
	)}
}

func (r *Results) count(pkg model.Package, funcs, considered int) *Metric {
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
	metric.Funcs += funcs
	metric.Considered += considered
	return metric
}

func (r *Results) add(metric *Metric, result Result) {
	r.findings = append(r.findings, result)
}

func (r *Results) pass(metric *Metric, count int) {
	metric.Passing += count
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func percent(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", float64(part)/float64(whole)*100)
}
