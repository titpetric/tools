package modcheck

import (
	"context"
	"fmt"
	"iter"
	"sort"
	"strconv"
	"strings"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/modproxy"
)

type Result struct {
	Rule     string
	Severity model.Severity

	Symbol  string
	Message string

	Position model.Position
}

func (r Result) Issue() model.Issue {
	position := r.Position
	if position.File == "" {
		position.File = "go.mod"
	}

	return model.Issue{
		Linter:   Name,
		Rule:     r.Rule,
		Severity: r.Severity,
		Position: position,
		Symbol:   r.Symbol,
		Message:  r.Message,
	}
}

type Results struct {
	findings []Result

	deps    map[string]*Dependency
	modules int

	sums  []model.Sum
	sizes map[string]int64
}

func (r *Results) add(result Result) {
	r.findings = append(r.findings, result)
}

func (r *Results) ask(ctx context.Context, proxy *modproxy.Client, deps map[string]*Dependency) {
	if proxy == nil || len(deps) == 0 {
		return
	}

	versions := make(map[string]string, len(deps))
	for path, dep := range deps {
		if dep.Version != "" {
			versions[path] = dep.Version
		}
	}

	r.sizes = map[string]int64{}
	for path, info := range proxy.LookupAll(ctx, versions) {
		r.sizes[path+"@"+info.Version] = info.Size

		dep, known := deps[path]
		if !known {
			continue
		}
		dep.Size = info.Size
		dep.requires = info.Requires
		if info.Behind() {
			dep.Latest = info.Latest
		}
	}

	unasked := r.unasked()
	for path, size := range proxy.SizeAll(ctx, unasked) {
		r.sizes[path+"@"+unasked[path]] = size
	}

	reach(deps)
}

func (r *Results) unasked() map[string]string {
	out := map[string]string{}

	for _, sum := range r.sums {
		if !sum.Zip {
			continue
		}
		if _, known := r.sizes[sum.Path+"@"+sum.Version]; known {
			continue
		}
		if _, asked := out[sum.Path]; asked {
			continue
		}
		out[sum.Path] = sum.Version
	}

	return out
}

func reach(deps map[string]*Dependency) {
	answered := false
	for _, dep := range deps {
		if len(dep.requires) > 0 {
			answered = true
			break
		}
	}
	if !answered {
		return
	}

	for path, dep := range deps {
		seen := map[string]bool{path: true}
		queue := append([]string(nil), dep.requires...)

		dep.Weight = dep.Size
		for len(queue) > 0 {
			next := queue[0]
			queue = queue[1:]
			if seen[next] {
				continue
			}
			seen[next] = true

			other, carried := deps[next]
			if !carried {
				continue
			}
			dep.Reach++
			dep.Weight += other.Size
			queue = append(queue, other.requires...)
		}
	}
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
	for path, dep := range r.deps {
		metrics.AddPackage(path, *dep)
	}
	return metrics
}

func (r Results) Statistics() []model.Statistics {
	deps := sorted(r.deps)
	if len(deps) == 0 {
		return nil
	}

	out := []model.Statistics{r.dependencies(deps)}
	if table, ok := r.repeated(); ok {
		out = append(out, table)
	}
	return out
}

func (r Results) dependencies(deps []*Dependency) model.Statistics {
	rows := make([][]string, 0, len(deps))
	var size int64
	var shipped, unused int

	for _, dep := range deps {
		size += dep.Size
		switch {
		case dep.Shipped():
			shipped++
		case dep.Files == 0 && !dep.Indirect:
			unused++
		}

		rows = append(rows, []string{
			dep.Path,
			dep.Version,
			bytes(dep.Size),
			reached(dep.Reach, dep.Weight),
			bytes(dep.Weight),
			strconv.Itoa(dep.Files),
			strconv.Itoa(dep.Packages),
			strconv.Itoa(dep.Symbols),
			dep.Kind(),
			dep.Latest,
		})
	}

	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	return model.NewStatistics(
		[]string{"Import", "Version", "Size", "Deps", "Total", "Files", "Pkgs", "Symbols", "Kind", "Behind"},
		rows,
		model.HeaderText(header(r.modules)),
		model.FooterText(footer(len(deps), shipped, unused, size)),
	)
}

func (r Results) repeated() (model.Statistics, bool) {
	found := duplicates(r.sums, r.sizes)
	if len(found) == 0 {
		return model.Statistics{}, false
	}

	rows := make([][]string, 0, len(found))
	var overhead int64
	var linked int

	for _, entry := range found {
		overhead += entry.Overhead
		if len(entry.Linked) > 1 {
			linked++
		}

		rows = append(rows, []string{
			entry.Base,
			strconv.Itoa(entry.Versions),
			strings.Join(entry.Linked, ", "),
			bytes(entry.Size),
			bytes(entry.Overhead),
		})
	}

	return model.NewStatistics(
		[]string{"Module", "Versions", "Linked", "Size", "Overhead"},
		rows,
		model.HeaderText("Modules go.sum records at more than one version. A version that is not linked was read for its requirements and not downloaded."),
		model.FooterText(repeatedFooter(len(found), linked, overhead)),
	), true
}

func repeatedFooter(modules, linked int, overhead int64) string {
	out := fmt.Sprintf("%d modules recorded at more than one version, %d linked more than once", modules, linked)
	if overhead > 0 {
		out += ", " + bytes(overhead) + " of it linked twice or more"
	}
	return out + "."
}

func reached(count int, weight int64) string {
	if weight == 0 {
		return "-"
	}
	return strconv.Itoa(count)
}

func footer(deps, shipped, unused int, size int64) string {
	out := fmt.Sprintf("%d dependencies, %d linked by a consumer", deps, shipped)
	if size > 0 {
		out += ", " + bytes(size)
	}
	return fmt.Sprintf("%s, %d required and unimported.", out, unused)
}

func header(modules int) string {
	if modules == 1 {
		return "What the module depends on, and how far each dependency reaches in."
	}
	return fmt.Sprintf("What %d modules depend on, and how far each dependency reaches in.", modules)
}

func bytes(size int64) string {
	switch {
	case size <= 0:
		return "-"
	case size >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(size)/(1<<20))
	case size >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(size)/(1<<10))
	}
	return fmt.Sprintf("%d B", size)
}
