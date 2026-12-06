package coverage

import (
	"context"
	"fmt"
	"strings"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/refindex"
)

const Name = "coverage"

const RuleUncovered = "uncovered"

type Linter struct {
	Tag string
}

func New() *Linter {
	return &Linter{Tag: "integration"}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	root = root.WithTagged(l.Tag)

	var results Results

	claimed := claims(root)
	index := refindex.Build(root)

	for _, def := range root.Packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if def.Package.Package == "main" || def.Package.TestPackage {
			continue
		}

		tested := claimed[def.Package.Path]

		var (
			found        []Result
			exported     int
			covered      int
			constructors int
		)
		for _, decls := range []model.DeclarationList{def.Types, def.Funcs} {
			for _, decl := range decls {
				if !reachable(def, decl) {
					continue
				}

				exported++
				if isConstructor(decl) {
					constructors++
				}
				if reached(index, tested, def, decl) {
					covered++
					continue
				}
				found = append(found, result(def.Package, decl))
			}
		}

		metric := results.count(def.Package, exported, covered, constructors)
		for _, result := range found {
			results.add(metric, result)
		}
	}

	return results, nil
}

func reachable(def *model.Definition, decl *model.Declaration) bool {
	if !decl.IsExported() || decl.IsTestScope() || deprecated(decl.Doc) {
		return false
	}
	if file, known := def.Files.Find(decl.File); known && file.Generated {
		return false
	}
	return true
}

func deprecated(doc string) bool {
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "Deprecated:") {
			return true
		}
	}
	return false
}

func isConstructor(decl *model.Declaration) bool {
	return decl.Kind == model.FuncKind &&
		decl.Receiver == "" &&
		len(decl.Returns) > 0 &&
		strings.HasPrefix(decl.Name, "New")
}

func reached(index *refindex.Index, claimed map[string]bool, def *model.Definition, decl *model.Declaration) bool {
	symbol := decl.Symbol()
	if covers(claimed, symbol) {
		return true
	}
	return index.TestedDirect(refindex.Key{
		ImportPath: def.Package.ImportPath,
		Symbol:     symbol,
	})
}

func covers(claimed map[string]bool, symbol string) bool {
	return claimed[symbol] || claimed[strings.ReplaceAll(symbol, ".", "")]
}

func claims(root *model.DocumentRoot) map[string]map[string]bool {
	claimed := map[string]map[string]bool{}

	for _, def := range root.Packages {
		for _, decl := range def.Funcs {
			if decl.Receiver != "" || !decl.IsTestScope() {
				continue
			}

			names := subjects(decl.Name)
			if len(names) == 0 {
				continue
			}

			path := def.Package.Path
			if claimed[path] == nil {
				claimed[path] = map[string]bool{}
			}
			for _, name := range names {
				claimed[path][name] = true
			}
		}
	}

	return claimed
}

func subjects(name string) []string {
	base := strings.TrimPrefix(name, "Test")
	if base == name {
		base = strings.TrimPrefix(name, "Benchmark")
	}
	if base == name || base == "" {
		return nil
	}

	parts := strings.Split(base, "_")
	if parts[0] == "" {
		return nil
	}

	names := []string{parts[0], "New" + parts[0]}
	if len(parts) > 1 && parts[1] != "" {
		names = append(names, parts[0]+"."+parts[1])
	}
	return names
}

func result(pkg model.Package, decl *model.Declaration) Result {
	symbol := decl.Symbol()
	return Result{
		Rule:     RuleUncovered,
		Symbol:   symbol,
		Position: decl.Position(pkg),
		Message:  fmt.Sprintf("no test references this symbol, and none is named %s", wanted(symbol)),
	}
}

func wanted(symbol string) string {
	return "Test" + strings.ReplaceAll(symbol, ".", "_")
}
