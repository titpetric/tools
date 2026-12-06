package pairing

import (
	"fmt"
	"iter"
	"sort"
	"strconv"

	"github.com/titpetric/tools/splint/model"
)

type Result struct {
	Rule string

	Position model.Position

	Message string
}

func (r Result) Issue() model.Issue {
	return model.Issue{
		Linter:   Name,
		Rule:     r.Rule,
		Severity: severity(r.Rule),
		Position: r.Position,
		Message:  r.Message,
	}
}

func severity(rule string) model.Severity {
	if rule == RuleOrphan {
		return model.SeverityError
	}
	return model.SeverityWarn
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
	var files, paired, standaloneFiles, standaloneTests, testedElsewhere int

	for _, path := range r.order {
		metric := r.packages[path]
		files += metric.Files
		paired += metric.Paired
		standaloneFiles += metric.StandaloneFiles
		standaloneTests += metric.StandaloneTests
		testedElsewhere += metric.TestedElsewhere
		rows = append(rows, []string{
			path,
			strconv.Itoa(metric.Files),
			strconv.Itoa(metric.Tests),
			strconv.Itoa(metric.Paired),
			strconv.Itoa(metric.StandaloneFiles),
			strconv.Itoa(metric.StandaloneTests),
			strconv.Itoa(metric.TestedElsewhere),
		})
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	return []model.Statistics{model.NewStatistics(
		[]string{"Package", "Files", "Tests", "Paired", "Standalone files", "Standalone tests", "Tested elsewhere"},
		rows,
		model.HeaderText("Files and the tests named after them, by package."),
		model.FooterText(fmt.Sprintf("%d of %d files have a test beside them across %s, leaving %s and %s standing alone, with %s tested from another package.",
			paired, files, plural(len(r.order), "package"), plural(standaloneFiles, "file"), plural(standaloneTests, "test"), plural(testedElsewhere, "file"))),
	)}
}

func plural(count int, word string) string {
	if count == 1 {
		return "1 " + word
	}
	return strconv.Itoa(count) + " " + word + "s"
}

func (r *Results) count(pkg model.Package, files, tests int) *Metric {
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
	metric.Files += files
	metric.Tests += tests
	return metric
}

func (r *Results) add(metric *Metric, result Result) {
	r.findings = append(r.findings, result)
	metric.StandaloneFiles++
}

func (r *Results) addTest(result Result) {
	r.findings = append(r.findings, result)
}
