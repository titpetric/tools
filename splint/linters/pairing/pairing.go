package pairing

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/refindex"
)

const Name = "pairing"

const (
	RuleUnpaired = "unpaired"

	RuleOrphan = "orphan"
)

type Linter struct {
	Tag string

	Allow []string
}

func New() *Linter {
	return &Linter{Tag: "integration"}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	root = root.WithTagged(l.Tag)

	var (
		results Results
		groups  = map[string]*group{}
		order   []string
	)

	for _, def := range root.Packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		key := def.Package.Path
		if key == "" {
			key = def.Package.ImportPath
		}

		found, known := groups[key]
		if !known {
			found = newGroup(l.Tag)
			groups[key] = found
			order = append(order, key)
		}
		found.read(def)
	}

	index := refindex.Build(root)

	for _, key := range order {
		groups[key].report(index, &results, l.Allow)
	}

	return results, nil
}

type group struct {
	tag string

	pkg    model.Package
	named  bool
	files  map[string]model.File
	tested map[string]model.File

	bases map[string]bool

	symbols map[string][]refindex.Key
}

func newGroup(tag string) *group {
	return &group{
		tag:     tag,
		files:   map[string]model.File{},
		tested:  map[string]model.File{},
		bases:   map[string]bool{},
		symbols: map[string][]refindex.Key{},
	}
}

func (g *group) read(def *model.Definition) {
	if !g.named || (g.pkg.TestPackage && !def.Package.TestPackage) {
		g.pkg = def.Package
		g.named = true
	}

	for _, file := range def.Files {
		if !file.Test {
			g.bases[file.Base()] = true
		}
		if file.Generated || packageDoc(def, file) {
			continue
		}
		if file.Test {
			g.tested[g.testBase(file)] = file
			continue
		}
		g.files[file.Base()] = file
	}

	for _, decl := range def.Order() {
		if decl.IsTestScope() || !decl.IsExported() {
			continue
		}
		if file, known := def.Files.Find(decl.File); known && file.Generated {
			continue
		}
		base := strings.TrimSuffix(decl.File, ".go")
		g.symbols[base] = append(g.symbols[base], refindex.Key{
			ImportPath: def.Package.ImportPath,
			Symbol:     decl.Symbol(),
		})
	}
}

func packageDoc(def *model.Definition, file model.File) bool {
	if file.Test || (file.Name != "doc.go" && file.Name != "docs.go") {
		return false
	}
	for _, decls := range []model.DeclarationList{def.Types, def.Funcs, def.Consts, def.Vars} {
		for _, decl := range decls {
			if decl.File == file.Name {
				return false
			}
		}
	}
	return true
}

func (g *group) testBase(file model.File) string {
	base := file.Base()
	if g.tag == "" {
		return base
	}
	if trimmed := strings.TrimSuffix(base, "_"+g.tag); trimmed != base && trimmed != "" {
		return trimmed
	}
	return base
}

func (g *group) report(index *refindex.Index, results *Results, allow []string) {
	metric := results.count(g.pkg, len(g.files), len(g.tested))

	if g.exempt(allow) || g.pkg.Package == "main" {
		return
	}

	paired := 0
	var standalone []string
	for base := range g.files {
		if _, known := g.tested[base]; known {
			paired++
			continue
		}
		standalone = append(standalone, base)
	}

	var orphans []string
	for base := range g.tested {
		if !g.bases[base] {
			orphans = append(orphans, base)
		}
	}

	sort.Strings(standalone)
	sort.Strings(orphans)

	metric.Paired += paired
	metric.StandaloneTests += len(orphans)

	for _, base := range standalone {
		if g.testedElsewhere(index, base) {
			metric.TestedElsewhere++
			continue
		}
		file := g.files[base]
		results.add(metric, Result{
			Rule:     RuleUnpaired,
			Position: position(g.pkg, file),
			Message:  fmt.Sprintf("%s has no %s_test.go beside it", file.Name, base),
		})
	}

	if excused(g.pkg) {
		return
	}

	for _, base := range orphans {
		file := g.tested[base]
		results.addTest(Result{
			Rule:     RuleOrphan,
			Position: position(g.pkg, file),
			Message:  fmt.Sprintf("%s has no %s.go beside it", file.Name, base),
		})
	}
}

func (g *group) exempt(allow []string) bool {
	for _, prefix := range allow {
		if pathHasPrefix(g.pkg.ImportPath, prefix) || pathHasPrefix(g.pkg.Path, prefix) {
			return true
		}
	}
	return false
}

func pathHasPrefix(path, prefix string) bool {
	path, prefix = cleanPath(path), cleanPath(prefix)
	if prefix == "" {
		return false
	}
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

func cleanPath(path string) string {
	return strings.Trim(strings.TrimPrefix(filepath.ToSlash(path), "."), "/")
}

func excused(pkg model.Package) bool {
	if strings.Contains(strings.TrimSuffix(pkg.Package, "_test"), "test") {
		return true
	}
	return inTestDirectory(pkg.Path) || inTestDirectory(pkg.ImportPath)
}

func inTestDirectory(path string) bool {
	path = strings.TrimPrefix(path, ".")
	for _, segment := range strings.Split(filepath.ToSlash(path), "/") {
		switch segment {
		case "test", "tests":
			return true
		}
	}
	return false
}

func (g *group) testedElsewhere(index *refindex.Index, base string) bool {
	keys := g.symbols[base]
	if len(keys) == 0 {
		return false
	}
	for _, key := range keys {
		if !index.TestedDirect(key) {
			return false
		}
	}
	return true
}

func position(pkg model.Package, file model.File) model.Position {
	dir := strings.TrimPrefix(strings.TrimPrefix(pkg.Path, "."), "/")
	name := file.Name
	if dir != "" {
		name = dir + "/" + name
	}
	return model.Position{Package: pkg.Package, File: name}
}
