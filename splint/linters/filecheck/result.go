package filecheck

import (
	"fmt"
	"iter"
	"sort"
	"strconv"

	"github.com/titpetric/tools/splint/model"
)

var lengthBuckets = []int{50, 100, 200, 400, 800}

const longestFiles = 10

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
	files    map[string]*Metric
	order    []string

	max   int
	tuned bool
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
	for path, metric := range r.files {
		metrics.AddFile(path, *metric)
	}
	return metrics
}

func (r Results) Statistics() []model.Statistics {
	if len(r.order) == 0 {
		return nil
	}
	return []model.Statistics{r.histogram(), r.longest()}
}

func (r Results) histogram() model.Statistics {
	counts := make([]int, len(lengthBuckets)+1)
	var lines, longest int

	for _, path := range r.order {
		metric := r.files[path]
		counts[bucket(metric.Lines)]++
		lines += metric.Lines
		if metric.Lines > longest {
			longest = metric.Lines
		}
	}

	rows := make([][]string, 0, len(counts))
	for index, count := range counts {
		rows = append(rows, []string{
			bucketLabel(index),
			strconv.Itoa(count),
			percent(count, len(r.order)),
		})
	}

	return model.NewStatistics(
		[]string{"Lines", "Files", "Share"},
		rows,
		model.HeaderText("How the files of the tree are spread by length."),
		model.FooterText(fmt.Sprintf("%d files, %d lines of code, %d on average, longest %d, %d over %s.",
			len(r.order), lines, lines/len(r.order), longest, len(r.findings), r.ceiling())),
	)
}

func (r Results) ceiling() string {
	if r.tuned {
		return "the ceiling each runs under"
	}
	return strconv.Itoa(r.max)
}

func (r Results) longest() model.Statistics {
	paths := make([]string, len(r.order))
	copy(paths, r.order)
	sort.SliceStable(paths, func(i, j int) bool {
		left, right := r.files[paths[i]], r.files[paths[j]]
		if left.Lines != right.Lines {
			return left.Lines > right.Lines
		}
		return paths[i] < paths[j]
	})
	if len(paths) > longestFiles {
		paths = paths[:longestFiles]
	}

	rows := make([][]string, 0, len(paths))
	for _, path := range paths {
		metric := r.files[path]
		rows = append(rows, []string{
			path,
			strconv.Itoa(metric.Lines),
			strconv.Itoa(metric.Size),
			mark(metric.Test),
			mark(metric.Long),
		})
	}

	return model.NewStatistics(
		[]string{"File", "Lines", "Bytes", "Test", "Reported"},
		rows,
		model.HeaderText("The longest files, which are the ones to split first."),
	)
}

func (r *Results) count(path string, file model.File) *Metric {
	if r.files == nil {
		r.files = map[string]*Metric{}
	}
	if _, known := r.files[path]; known {
		return nil
	}

	metric := &Metric{Lines: file.Lines, Size: file.Size, Test: file.Test}
	r.files[path] = metric
	r.order = append(r.order, path)
	return metric
}

func (r *Results) add(metric *Metric, result Result) {
	r.findings = append(r.findings, result)
	metric.Long = true
}

func bucket(lines int) int {
	for index, bound := range lengthBuckets {
		if lines <= bound {
			return index
		}
	}
	return len(lengthBuckets)
}

func bucketLabel(index int) string {
	if index == len(lengthBuckets) {
		return strconv.Itoa(lengthBuckets[index-1]+1) + "+"
	}
	low := 1
	if index > 0 {
		low = lengthBuckets[index-1] + 1
	}
	return strconv.Itoa(low) + "-" + strconv.Itoa(lengthBuckets[index])
}

func mark(set bool) string {
	if set {
		return "yes"
	}
	return "-"
}

func percent(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", float64(part)/float64(whole)*100)
}
