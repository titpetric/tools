package modcheck

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/gomod"
	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/modproxy"
)

const Name = "modcheck"

const (
	RuleReplace = "replace"

	RuleUnused = "unused"

	RuleMajors = "majors"

	RuleThin = "thin"

	RuleBlank = "blank"
)

func wiring(def *model.Definition, file string) bool {
	return def.Package.Package == "main" ||
		def.Package.TestPackage ||
		strings.HasSuffix(file, "_test.go")
}

type Linter struct {
	Proxy *modproxy.Client
}

func New() *Linter {
	return &Linter{Proxy: modproxy.New()}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	catalogue := gomod.NewCatalogue(root)

	usage, err := measure(ctx, root, catalogue)
	if err != nil {
		return nil, err
	}

	results := Results{deps: usage, modules: len(catalogue.Modules()), sums: catalogue.Sums()}
	results.ask(ctx, l.Proxy, usage)

	report(&results, catalogue, usage)
	blanks(&results, root, catalogue)

	if l.Proxy != nil {
		_ = l.Proxy.Flush()
	}

	return results, nil
}

func blanks(results *Results, root *model.DocumentRoot, catalogue *gomod.Catalogue) {
	for _, def := range root.Packages {
		for _, file := range def.Imports.Keys() {
			if wiring(def, file) {
				continue
			}

			for _, literal := range def.Imports[file] {
				if !blankImport(literal) {
					continue
				}

				imported := importPath(literal)
				if imported == "embed" || catalogue.Owns(imported) {
					continue
				}

				results.add(Result{
					Rule:     RuleBlank,
					Severity: model.SeverityWarn,
					Symbol:   imported,
					Position: model.Position{Package: def.Package.Package, File: where(def, file)},
					Message: fmt.Sprintf("%s is imported for its side effect from %s, which wires no binary: what a program links is decided by the program",
						imported, file),
				})
			}
		}
	}
}

func where(def *model.Definition, file string) string {
	dir := strings.TrimPrefix(strings.TrimPrefix(def.Package.Path, "."), "/")
	return path.Join(dir, file)
}

func measure(ctx context.Context, root *model.DocumentRoot, catalogue *gomod.Catalogue) (map[string]*Dependency, error) {
	deps := map[string]*Dependency{}

	get := func(require model.Require) *Dependency {
		dep, known := deps[require.Path]
		if !known {
			dep = &Dependency{
				Path:     require.Path,
				Version:  require.Version,
				Indirect: require.Indirect,
				packages: map[string]bool{},
				symbols:  map[string]bool{},
				testOnly: true,
			}
			deps[require.Path] = dep
		}
		return dep
	}

	for _, def := range root.Packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		byName, _ := def.Imports.Map(def.Imports.All())

		for file, imports := range def.Imports {
			test := def.Package.TestPackage || strings.HasSuffix(file, "_test.go")

			counted := map[string]bool{}

			for _, literal := range imports {
				require, ok := catalogue.Owner(importPath(literal))
				if !ok {
					continue
				}
				dep := get(require)
				if !counted[require.Path] {
					counted[require.Path] = true
					dep.Files++
				}
				dep.packages[def.Package.ImportPath] = true
				if !test {
					dep.testOnly = false
				}
				if blankImport(literal) {
					dep.blank = true
				}
			}
		}

		for _, decl := range def.Funcs {
			for name, symbols := range decl.References {
				path, known := byName[name]
				if !known {
					continue
				}
				require, ok := catalogue.Owner(path)
				if !ok {
					continue
				}
				dep := get(require)
				for _, symbol := range symbols {
					dep.symbols[name+"."+symbol] = true
				}
			}
		}

		for _, decl := range def.Order() {
			for _, typ := range typePositions(decl) {
				name, symbol, ok := qualified(typ)
				if !ok {
					continue
				}
				path, known := byName[name]
				if !known {
					continue
				}
				require, ok := catalogue.Owner(path)
				if !ok {
					continue
				}
				get(require).symbols[name+"."+symbol] = true
			}
		}
	}

	for _, require := range catalogue.Requires() {
		get(require)
	}

	for _, dep := range deps {
		dep.Packages = len(dep.packages)
		dep.Symbols = len(dep.symbols)
		if dep.Files == 0 {
			dep.testOnly = false
		}
		if replace, ok := catalogue.Replaced(dep.Path); ok {
			dep.Replaced = replace.NewPath
		}
	}

	return deps, nil
}

func importPath(literal string) string {
	if at := strings.LastIndex(literal, " "); at >= 0 {
		literal = literal[at+1:]
	}
	return strings.Trim(literal, `"`)
}

func blankImport(literal string) bool {
	return strings.HasPrefix(literal, "_ ")
}

func typePositions(decl *model.Declaration) []string {
	types := make([]string, 0, len(decl.Fields)+len(decl.Arguments)+len(decl.Returns)+1)

	if decl.Type != "" {
		types = append(types, decl.Type)
	}
	for _, field := range decl.Fields {
		if field != nil && field.Type != "" {
			types = append(types, field.Type)
		}
	}
	types = append(types, decl.Arguments...)
	types = append(types, decl.Returns...)

	return types
}

func qualified(typ string) (name, symbol string, ok bool) {
	ref := model.TypeRef(typ)

	dot := strings.IndexByte(ref, '.')
	if dot < 0 {
		return "", "", false
	}

	name, symbol = ref[:dot], ref[dot+1:]
	if !model.IsPackageName(name) || !model.IsPackageName(symbol) {
		return "", "", false
	}
	return name, symbol, true
}

func report(results *Results, catalogue *gomod.Catalogue, deps map[string]*Dependency) {
	for _, replace := range catalogue.Replaces() {
		results.add(Result{
			Rule:     RuleReplace,
			Severity: model.SeverityError,
			Symbol:   replace.Path,
			Message: fmt.Sprintf("go.mod replaces %s with %s, so what this builds against is not what it requires",
				replace.Path, replace.NewPath),
		})
	}

	byBase := map[string][]string{}
	for _, dep := range sorted(deps) {
		if !dep.Indirect {
			byBase[gomod.Base(dep.Path)] = append(byBase[gomod.Base(dep.Path)], dep.Path)
		}

		switch {
		case dep.Indirect:

		case dep.Files == 0:
			results.add(Result{
				Rule:     RuleUnused,
				Severity: model.SeverityWarn,
				Symbol:   dep.Path,
				Message: fmt.Sprintf("%s is required and nothing imports it, so either go mod tidy has not run or it is reached from a build this parse did not read",
					dep.Path),
			})

		case dep.blank:

		case dep.Files == 1 && dep.Symbols == 1:
			results.add(Result{
				Rule:     RuleThin,
				Severity: model.SeverityInfo,
				Symbol:   dep.Path,
				Message: fmt.Sprintf("%s is reached from one file through one symbol, which is usually cheaper to inline than to depend on",
					dep.Path),
			})
		}
	}

	for base, paths := range byBase {
		if len(paths) < 2 {
			continue
		}
		sort.Strings(paths)
		results.add(Result{
			Rule:     RuleMajors,
			Severity: model.SeverityWarn,
			Symbol:   base,
			Message: fmt.Sprintf("%s is required at two majors, %s, so both link in and the types of one do not satisfy the interfaces of the other",
				base, strings.Join(paths, " and ")),
		})
	}
}

func sorted(deps map[string]*Dependency) []*Dependency {
	out := make([]*Dependency, 0, len(deps))
	for _, dep := range deps {
		out = append(out, dep)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}
