package imports

import (
	"fmt"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/gomod"
	"github.com/titpetric/tools/splint/importfmt"
	"github.com/titpetric/tools/splint/model"
)

type Spread struct {
	Path string

	Files    int
	Packages int
	Worst    int

	WorstPackage string

	Local bool

	Std bool

	packages map[string]map[string]bool
}

func (s *Spread) External() bool {
	return !s.Local && !s.Std
}

func (l *Linter) spread(root *model.DocumentRoot, results *Results) {
	catalogue := gomod.NewCatalogue(root)

	byPath := map[string]*Spread{}
	files := 0

	for _, def := range root.Packages {
		for _, file := range def.Files {
			if file.Test && !l.Pollution.Tests {
				continue
			}
			files++

			for _, spec := range file.ImportDecls.Specs() {
				entry, known := byPath[spec.Path]
				if !known {
					entry = &Spread{
						Path:     spec.Path,
						Local:    catalogue.Owns(spec.Path),
						Std:      importfmt.Group(model.ImportSpec{Path: spec.Path}, importfmt.Options{}) == importfmt.GroupStd,
						packages: map[string]map[string]bool{},
					}
					byPath[spec.Path] = entry
				}

				where := packageDir(def)
				if entry.packages[where] == nil {
					entry.packages[where] = map[string]bool{}
				}
				entry.packages[where][file.Name] = true
			}
		}
	}

	for _, entry := range byPath {
		for where, seen := range entry.packages {
			entry.Packages++
			entry.Files += len(seen)
			if len(seen) > entry.Worst {
				entry.Worst, entry.WorstPackage = len(seen), where
			}
		}
	}

	results.spread = sortSpread(byPath)
	results.files = files

	for _, entry := range results.spread {
		if !entry.External() || l.Pollution.Ignores(entry.Path) {
			continue
		}

		reason := l.polluted(entry, files)
		if reason == "" {
			continue
		}

		owner := entry.Path
		if required, ok := catalogue.Owner(entry.Path); ok {
			owner = required.Path
		}

		results.add(results.packageMetric(entry.WorstPackage), Result{
			Rule:     RulePollution,
			Severity: model.SeverityWarn,
			Position: model.Position{File: "go.mod"},
			Symbol:   owner,
			Message: fmt.Sprintf("%s is imported from %s in %s: %s", entry.Path,
				plural(entry.Files, "file"), plural(entry.Packages, "package"), reason),
		})
	}
}

func packageDir(def *model.Definition) string {
	dir := strings.TrimPrefix(strings.TrimPrefix(def.Package.Path, "."), "/")
	if dir == "" {
		return "."
	}
	return dir
}

func plural(n int, thing string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, thing)
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

func (l *Linter) polluted(entry *Spread, files int) string {
	var reasons []string

	if l.Pollution.PerPackage > 0 && entry.Worst >= l.Pollution.PerPackage {
		reasons = append(reasons, fmt.Sprintf("%d of them in %s alone", entry.Worst, entry.WorstPackage))
	}
	if l.Pollution.FileShare > 0 && files > 0 && float64(entry.Files) >= l.Pollution.FileShare*float64(files) {
		reasons = append(reasons, fmt.Sprintf("%.0f%% of the tree", 100*float64(entry.Files)/float64(files)))
	}

	return strings.Join(reasons, " and ")
}

func sortSpread(byPath map[string]*Spread) []*Spread {
	out := make([]*Spread, 0, len(byPath))
	for _, entry := range byPath {
		out = append(out, entry)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Files != out[j].Files {
			return out[i].Files > out[j].Files
		}
		return out[i].Path < out[j].Path
	})

	return out
}
