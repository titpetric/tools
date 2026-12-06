package integration

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const Name = "integration"

const (
	RuleBoundary = "boundary"
	RuleFilename = "filename"
	RuleTag      = "tag"
	RuleTestMain = "testmain"
)

const DefaultTag = "integration"

const suffix = "_integration_test.go"

type Linter struct {
	Enabled bool

	Tag string

	Storage []string

	Depth int
}

const DefaultDepth = 3

func New() *Linter {
	return &Linter{Tag: DefaultTag, Depth: DefaultDepth}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	var results Results
	if !l.Enabled {
		return results, nil
	}

	tag := l.Tag
	if tag == "" {
		tag = DefaultTag
	}

	tagged := root.WithTagged(tag)
	scope := newScope(tagged, l.storage)
	for _, dir := range directories(root.Packages) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		l.lintDir(&results, scope, dir, tag)
	}
	for _, def := range tagged.Packages {
		if def != nil && def.TestPackage {
			l.lintTestMain(&results, scope, def, tag)
		}
	}

	return results, nil
}

func (l *Linter) lintTestMain(results *Results, scope *scope, def *model.Definition, tag string) {
	name := strings.TrimSuffix(def.Package.Package, "_test")
	if name == "e2e" || strings.Contains(name, "test") {
		return
	}

	for _, decl := range def.Funcs {
		if decl.Name != "TestMain" || decl.Receiver != "" || !decl.IsTestScope() {
			continue
		}
		reason := scope.databaseReason(decl, l.Depth)
		if reason == "" {
			continue
		}
		results.add(Result{
			Rule:     RuleTestMain,
			Severity: model.SeverityError,
			Symbol:   decl.Name,
			Position: decl.Position(def.Package),
			Reason:   reason,
			Message: fmt.Sprintf("TestMain %s: every test of %s needs a database; move them behind //go:build %s, or name the package e2e or *test*",
				reason, name, tag),
		})
	}
}

func (l *Linter) lintDir(results *Results, scope *scope, dir []*model.Definition, tag string) {
	metric := results.count(dir[0].Package)
	path := dirPath(dir[0].Package)

	for _, def := range dir {
		for _, name := range def.Excluded.Keys() {
			if !model.BehindTag(def.Excluded[name], tag) {
				continue
			}
			metric.Integration++
			position := model.Position{Package: def.Package.Package, File: join(path, name)}
			if !strings.HasSuffix(name, suffix) {
				results.add(Result{
					Rule:     RuleFilename,
					Severity: model.SeverityError,
					Symbol:   name,
					Position: position,
					Message: fmt.Sprintf("%s sits behind //go:build %s; name it %s",
						name, tag, strings.TrimSuffix(name, "_test.go")+suffix),
				})
			}
		}
	}

	for _, def := range dir {
		for _, file := range def.Files {
			if !file.Test || file.Generated {
				continue
			}
			position := model.Position{Package: def.Package.Package, File: join(path, file.Name)}
			if strings.HasSuffix(file.Name, suffix) {
				results.add(Result{
					Rule:     RuleTag,
					Severity: model.SeverityError,
					Symbol:   file.Name,
					Position: position,
					Message:  fmt.Sprintf("%s does not open on //go:build %s, so a plain go test runs it", file.Name, tag),
				})
				continue
			}
			l.lintFile(results, metric, scope, def, file, tag)
		}
	}
}

func (l *Linter) lintFile(results *Results, metric *Metric, scope *scope, def *model.Definition, file model.File, tag string) {
	fix := fmt.Sprintf("move it to %s with //go:build %s", strings.TrimSuffix(file.Name, "_test.go")+suffix, tag)

	for _, decl := range def.Funcs {
		if decl.File != file.Name || !isTest(decl) {
			continue
		}
		metric.Tests++
		reason := scope.reason(decl, l.Depth)
		if reason == "" {
			continue
		}
		metric.Crossing++
		results.add(Result{
			Rule:     RuleBoundary,
			Severity: model.SeverityWarn,
			Symbol:   decl.Name,
			Position: decl.Position(def.Package),
			Reason:   reason,
			Message:  fmt.Sprintf("%s %s; %s", decl.Name, reason, fix),
		})
	}
}

func (l *Linter) storage(path string) bool {
	if len(l.Storage) == 0 {
		return strings.HasSuffix(path, "/storage") || strings.HasSuffix(path, "/store")
	}
	for _, listed := range l.Storage {
		if path == listed {
			return true
		}
	}
	return false
}

func directories(defs model.DefinitionList) [][]*model.Definition {
	byPath := map[string][]*model.Definition{}
	for _, def := range defs {
		if def == nil {
			continue
		}
		byPath[def.Package.Path] = append(byPath[def.Package.Path], def)
	}

	paths := make([]string, 0, len(byPath))
	for path := range byPath {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	out := make([][]*model.Definition, 0, len(paths))
	for _, path := range paths {
		out = append(out, byPath[path])
	}
	return out
}

func isTest(decl *model.Declaration) bool {
	if decl.Receiver != "" || !decl.IsTestScope() {
		return false
	}
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if strings.HasPrefix(decl.Name, prefix) {
			return true
		}
	}
	return false
}

func dirPath(pkg model.Package) string {
	return strings.TrimPrefix(strings.TrimPrefix(pkg.Path, "."), "/")
}

func join(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}
