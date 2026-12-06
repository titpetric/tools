package imports

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/titpetric/tools/splint/importfmt"
	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/resolve"
)

const Name = "imports"

const (
	RuleCollision = "collision"

	RuleFormat = "format"

	RuleUnused = "unused"

	RuleUnresolved = "unresolved"

	RuleMoved = "moved"

	RulePollution = "pollution"
)

const FixAttr = "fix"

const FixCommand = "splint fix"

type Pollution struct {
	PerPackage int

	FileShare float64

	Tests bool

	Ignore []string
}

var DefaultIgnore = []string{
	"golang.org/x",
	"github.com/spf13/pflag",
}

func (p Pollution) Ignores(path string) bool {
	for _, prefix := range p.Ignore {
		prefix = strings.TrimSuffix(prefix, "/")
		if prefix == "" {
			continue
		}
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

type Linter struct {
	Options importfmt.Options

	Aliases map[string]string

	Pollution Pollution
}

func New() *Linter {
	return &Linter{
		Options:   importfmt.NewOptions(),
		Pollution: Pollution{PerPackage: 2, FileShare: 0.5, Tests: true, Ignore: slices.Clone(DefaultIgnore)},
	}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	var results Results

	index := resolve.New(root, l.Aliases)
	options := l.options(root)

	for _, def := range root.Packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		names, collisions := def.Imports.Map(def.Imports.All())
		metric := results.count(def, len(names))

		for _, collision := range collisions {
			results.add(metric, Result{
				Rule:     RuleCollision,
				Severity: model.SeverityWarn,
				Position: model.Position{Package: def.Package.Package, File: importFile(def)},
				Message:  collision.Error(),
			})
		}

		l.block(&results, metric, root, def, index, options)
	}

	l.spread(root, &results)

	return results, nil
}

func (l *Linter) options(root *model.DocumentRoot) importfmt.Options {
	options := l.Options
	if options.Project == "" {
		options.Project = importfmt.Project(root)
	}
	return options
}

func (l *Linter) block(results *Results, metric *Metric, root *model.DocumentRoot, def *model.Definition, index importfmt.Resolver, options importfmt.Options) {
	decisions := importfmt.Decide(root, def, index, options)
	l.packageClause(results, metric, root, def)

	for _, file := range def.Files {
		decision, known := decisions[file.Name]
		if !known {
			continue
		}
		metric.Considered++

		position := model.Position{Package: def.Package.Package, File: filePath(def, file.Name)}

		for _, unresolved := range decision.Unresolved {
			results.add(metric, Result{
				Rule:     RuleUnresolved,
				Severity: model.SeverityError,
				Position: position,
				Symbol:   unresolved.Name,
				Message:  unresolved.Message(),
			})
			metric.Unresolved++
		}

		for _, spec := range decision.Removed {
			results.add(metric, Result{
				Rule:     RuleUnused,
				Severity: model.SeverityError,
				Position: model.Position{Package: position.Package, File: position.File, Line: spec.Line},
				Symbol:   spec.Ref(),
				Message:  fmt.Sprintf("%s is imported and no name in the file reaches it", spec.Path),
				Fixable:  decision.Sound(),
			})
			metric.Unused++
		}

		for _, move := range decision.Moved {
			results.add(metric, Result{
				Rule:     RuleMoved,
				Severity: model.SeverityError,
				Position: model.Position{Package: position.Package, File: position.File, Line: move.From.Line},
				Symbol:   move.From.Ref(),
				Message:  fmt.Sprintf("%s names no package of the tree and %s is where it sits now", move.From.Path, move.To.Path),
				Fixable:  decision.Sound(),
			})
			metric.Moved++
		}

		if !decision.Changed(file.ImportDecls) {
			metric.Formatted++
			continue
		}

		results.add(metric, Result{
			Rule:     RuleFormat,
			Severity: model.SeverityError,
			Position: model.Position{Package: position.Package, File: position.File, Line: firstLine(file.ImportDecls)},
			Message:  formatMessage(file.ImportDecls, decision),
			Fixable:  decision.Sound(),
		})
	}
}

func formatMessage(current model.ImportDeclList, decision importfmt.Decision) string {
	var reasons []string

	if len(current) > 1 {
		reasons = append(reasons, fmt.Sprintf("%d import declarations to merge", len(current)))
	}
	if len(decision.Added) > 0 {
		reasons = append(reasons, fmt.Sprintf("%d to add", len(decision.Added)))
	}
	if len(decision.Removed) > 0 {
		reasons = append(reasons, fmt.Sprintf("%d to remove", len(decision.Removed)))
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "the imports are not grouped and ordered to the house rule")
	}

	if !decision.Sound() {
		return "the import block cannot be written: " + strings.Join(reasons, ", ") + ", and a name in the file does not resolve"
	}

	return "the import block is not what it should be: " + strings.Join(reasons, ", ")
}

func firstLine(decls model.ImportDeclList) int {
	if len(decls) == 0 {
		return 0
	}
	return decls[0].Line
}

func filePath(def *model.Definition, name string) string {
	dir := strings.TrimPrefix(strings.TrimPrefix(def.Package.Path, "."), "/")
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

func importFile(def *model.Definition) string {
	dir := def.Package.Path
	if dir == "." || dir == "" {
		return "."
	}
	for len(dir) > 0 && (dir[0] == '.' || dir[0] == '/') {
		dir = dir[1:]
	}
	return dir
}
