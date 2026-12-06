package coverage

import (
	"bytes"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/template"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/render"
)

const (
	markPass = "✅"
	markFail = "❌"
)

type Options struct {
	Template string

	Verbose bool
}

type Row struct {
	Package   string
	Function  string
	Coverage  float64
	Cognitive int
}

func Data(root *model.DocumentRoot, verbose bool) []Row {
	var result []Row

	for _, def := range root.Packages {
		fns := def.Funcs.Filter(func(d *model.Declaration) bool {
			if verbose {
				return true
			}
			return d.Complexity != nil && d.Complexity.Coverage > 0
		})
		for _, fn := range fns {
			row := Row{
				Package:  def.Package.ImportPath,
				Function: combined(fn.Receiver, fn.Name),
			}
			if fn.Complexity != nil {
				row.Coverage = fn.Complexity.Coverage
				row.Cognitive = fn.Complexity.Cognitive
			}
			result = append(result, row)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		k, v := result[i], result[j]
		if k.Package != v.Package {
			return k.Package < v.Package
		}
		if k.Function != v.Function {
			return k.Function < v.Function
		}
		return k.Coverage > v.Coverage
	})

	return result
}

func Write(w io.Writer, root *model.DocumentRoot, opts Options) error {
	module := modulePath(root.Packages)

	functions := functionTable(Data(root, opts.Verbose), module)
	packages := packageTable(root.Packages, module)

	if opts.Template == "" {
		_, err := fmt.Fprintln(w, functions)
		return err
	}

	tmpl, err := template.ParseFiles(opts.Template)
	if err != nil {
		return err
	}

	data := struct {
		Packages  string
		Functions string
	}{
		Packages:  packages,
		Functions: functions,
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}

	_, err = fmt.Fprintln(w, buf.String())
	return err
}

func functionTable(rows []Row, module string) string {
	cells := make([][]string, 0, len(rows))
	for _, r := range rows {
		cells = append(cells, []string{
			mark(r.Coverage, r.Cognitive),
			relativePackage(module, r.Package),
			r.Function,
			fmt.Sprintf("%.2f%%", r.Coverage),
			fmt.Sprint(r.Cognitive),
		})
	}
	collapseColumn(cells, 1)

	return strings.TrimSpace(render.MarkdownTable([]string{"Status", "Package", "Function", "Coverage", "Cognitive"}, cells))
}

func packageTable(defs model.DefinitionList, module string) string {
	packages := make([]model.Package, 0, len(defs))
	for _, def := range defs {
		packages = append(packages, def.Package)
	}
	sort.Slice(packages, func(i, j int) bool {
		return packages[i].ImportPath < packages[j].ImportPath
	})

	cells := make([][]string, 0, len(packages))
	for _, pkg := range packages {
		complexity := pkg.Complexity
		if complexity == nil {
			complexity = &model.Complexity{}
		}

		cells = append(cells, []string{
			mark(complexity.Coverage, complexity.Cognitive),
			relativePackage(module, pkg.ImportPath),
			fmt.Sprintf("%.2f%%", complexity.Coverage),
			fmt.Sprint(complexity.Cognitive),
			fmt.Sprint(complexity.Lines),
		})
	}

	return strings.TrimSpace(render.MarkdownTable([]string{"Status", "Package", "Coverage", "Cognitive", "Lines"}, cells))
}

func mark(coverage float64, cognitive int) string {
	if cognitive == 0 || coverage > 80 || (coverage > 0 && cognitive <= 5) {
		return markPass
	}
	return markFail
}

func combined(receiver, name string) string {
	if receiver != "" {
		return strings.TrimLeft(receiver, "*") + "." + name
	}
	return name
}

func modulePath(defs model.DefinitionList) string {
	var path string
	for _, def := range defs {
		if def.Module == nil || def.Module.Path == "" {
			continue
		}
		if path != "" && path != def.Module.Path {
			return ""
		}
		path = def.Module.Path
	}
	return path
}

func relativePackage(module, importPath string) string {
	if module == "" {
		return importPath
	}
	if importPath == module {
		return "."
	}
	if rest, ok := strings.CutPrefix(importPath, module+"/"); ok {
		return rest
	}
	return importPath
}

func collapseColumn(rows [][]string, column int) {
	previous := ""
	for _, row := range rows {
		if column >= len(row) {
			continue
		}
		current := row[column]
		if current == previous {
			row[column] = ""
			continue
		}
		previous = current
	}
}
