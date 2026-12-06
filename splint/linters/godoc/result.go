package godoc

import (
	"fmt"
	"iter"
	"sort"
	"strconv"

	"github.com/titpetric/tools/splint/model"
)

type Result struct {
	Rule string

	Symbol string
	Kind   model.DeclarationKind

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
		Attrs:    map[string]string{"kind": r.Kind.String()},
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
	var exported, documented int

	for _, path := range r.order {
		metric := r.packages[path]
		exported += metric.Exported
		documented += metric.Documented
		rows = append(rows, []string{
			path,
			strconv.Itoa(metric.Exported),
			strconv.Itoa(metric.Documented),
			percent(metric.Documented, metric.Exported),
			strconv.Itoa(metric.Missing),
			strconv.Itoa(metric.Format),
			strconv.Itoa(metric.Verbose),
			strconv.Itoa(metric.Outweighs),
			strconv.Itoa(metric.Restates),
			strconv.Itoa(metric.None),
			strconv.Itoa(metric.Markdown),
			strconv.Itoa(metric.Internals),
		})
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	return []model.Statistics{model.NewStatistics(
		[]string{"Package", "Exported", "Documented", "Share", "Missing", "Format", "Verbose", "Outweighs", "Restates", "None", "Markdown", "Internals"},
		rows,
		model.HeaderText("Documentation of every exported symbol, by package."),
		model.FooterText(fmt.Sprintf("%d of %d exported symbols documented, %s, %s.",
			documented, exported, percent(documented, exported), plural(len(r.findings), "issue", "issues"))),
	)}
}

func (r *Results) count(pkg model.Package, exported int) *Metric {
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
	return metric
}

func (r *Results) add(metric *Metric, result Result) {
	r.findings = append(r.findings, result)

	switch result.Rule {
	case RuleMissing:
		metric.Missing++
	case RuleFormat:
		metric.Format++
	case RuleVerbose:
		metric.Verbose++
	case RuleOutweighs:
		metric.Outweighs++
	case RuleRestates:
		metric.Restates++
	case RuleNone:
		metric.None++
	case RuleMarkdown:
		metric.Markdown++
	case RuleInternals:
		metric.Internals++
	}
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
