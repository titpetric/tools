package imports

import (
	"fmt"
	"iter"
	"sort"
	"strconv"

	"github.com/titpetric/tools/splint/model"
)

type Result struct {
	Rule string

	Severity model.Severity

	Position model.Position

	Symbol string

	Message string

	Fixable bool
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
	if r.Fixable {
		issue.Attrs = map[string]string{FixAttr: FixCommand}
	}
	return issue
}

type Results struct {
	findings []Result
	packages map[string]*Metric
	order    []string

	spread []*Spread
	files  int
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
	return []model.Statistics{r.perPackage(), r.perDependency()}
}

func (r Results) perPackage() model.Statistics {
	rows := make([][]string, 0, len(r.order))
	var files, names, collisions, considered, formatted, unused, unresolved int

	for _, path := range r.order {
		metric := r.packages[path]
		files += metric.Files
		names += metric.Names
		collisions += metric.Collisions
		considered += metric.Considered
		formatted += metric.Formatted
		unused += metric.Unused
		unresolved += metric.Unresolved

		rows = append(rows, []string{
			path,
			strconv.Itoa(metric.Files),
			strconv.Itoa(metric.Names),
			strconv.Itoa(metric.Collisions),
			strconv.Itoa(metric.Formatted) + "/" + strconv.Itoa(metric.Considered),
			strconv.Itoa(metric.Unused),
			strconv.Itoa(metric.Unresolved),
		})
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	footer := fmt.Sprintf("%d import names across %d files in %d packages, %d meaning two things. %d of %d files hold the block they should, %d imports are unreached and %d names do not resolve.",
		names, files, len(r.order), collisions, formatted, considered, unused, unresolved)

	return model.NewStatistics(
		[]string{"Package", "Files", "Import names", "Collisions", "Formatted", "Unused", "Unresolved"},
		rows,
		model.HeaderText("The short names a package reaches its imports by, and whether its files write them the way the tree does."),
		model.FooterText(footer),
	)
}

func (r Results) perDependency() model.Statistics {
	rows := make([][]string, 0, len(r.spread))
	external, spread := 0, 0

	for _, entry := range r.spread {
		if !entry.External() {
			continue
		}
		external++
		if entry.Files > 1 {
			spread++
		}

		rows = append(rows, []string{
			entry.Path,
			strconv.Itoa(entry.Files),
			strconv.Itoa(entry.Packages),
			strconv.Itoa(entry.Worst),
			entry.WorstPackage,
		})
	}

	return model.NewStatistics(
		[]string{"Dependency", "Files", "Packages", "Most in one", "Which"},
		rows,
		model.HeaderText("How far each external dependency has reached. One file is one place to change when it goes."),
		model.FooterText(fmt.Sprintf("%d external dependencies over %d files, %d of them reaching more than one file.", external, r.files, spread)),
	)
}

func (r *Results) count(def *model.Definition, names int) *Metric {
	path := def.Package.ImportPath
	if path == "" {
		path = def.Package.Path
	}

	metric := r.packageMetric(path)
	metric.Files += len(def.Imports)
	metric.Names += names

	return metric
}

func (r *Results) packageMetric(path string) *Metric {
	if r.packages == nil {
		r.packages = map[string]*Metric{}
	}
	if path == "" {
		path = "."
	}

	metric, known := r.packages[path]
	if !known {
		metric = &Metric{}
		r.packages[path] = metric
		r.order = append(r.order, path)
	}

	return metric
}

func (r *Results) add(metric *Metric, result Result) {
	r.findings = append(r.findings, result)
	if result.Rule == RuleCollision {
		metric.Collisions++
	}
}
