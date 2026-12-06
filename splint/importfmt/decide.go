package importfmt

import (
	"fmt"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/resolve"
)

type Resolver interface {
	Lookup(def *model.Definition, name string) resolve.Result

	Name(importPath string) (string, bool)

	Moved(spec model.ImportSpec) resolve.Result
}

type Move struct {
	From model.ImportSpec
	To   model.ImportSpec
}

type Unresolved struct {
	Name string

	Symbols []string

	Candidates []string
}

func (u Unresolved) Message() string {
	reached := u.Name
	if len(u.Symbols) > 0 {
		reached += "." + u.Symbols[0]
	}

	if len(u.Candidates) > 0 {
		return fmt.Sprintf("%s reaches %s and %d packages answer to it: %s",
			reached, u.Name, len(u.Candidates), strings.Join(u.Candidates, ", "))
	}

	return fmt.Sprintf("%s reaches %s and no package of the tree, no file of it and no requirement is called that",
		reached, u.Name)
}

type Decision struct {
	Specs []model.ImportSpec

	Added   []model.ImportSpec
	Removed []model.ImportSpec

	Moved []Move

	Unresolved []Unresolved

	Tail string
}

func (d Decision) Text() string {
	return Render(d.Specs, d.Tail)
}

func (d Decision) Sound() bool {
	return len(d.Unresolved) == 0
}

func (d Decision) Changed(all model.ImportDeclList) bool {
	current := all.Free()

	if len(current) > 1 && len(d.Specs) > 0 {
		return true
	}

	if len(current) == 1 {
		if len(d.Specs) > 0 && current[0].Line == current[0].EndLine {
			return true
		}
		if len(d.Specs) == 0 && len(current[0].Specs) == 0 {
			return true
		}
	}

	return Render(current.Specs(), current.Tail()) != d.Text()
}

func Decide(root *model.DocumentRoot, def *model.Definition, idx Resolver, opts Options) map[string]Decision {
	if def == nil {
		return nil
	}

	declared := declaredNames(def)
	if def.TestPackage {
		for name := range declaredNames(sibling(root, def)) {
			declared[name] = true
		}
	}
	reached := reachedNames(def)

	out := map[string]Decision{}
	for _, file := range def.Files {
		if file.Generated {
			continue
		}
		if file.Directives {
			continue
		}
		if len(file.ImportDecls) == 0 && len(reached[file.Name]) == 0 {
			continue
		}
		out[file.Name] = decideFile(def, file, declared, reached[file.Name], idx, opts, forbidden(def, file))
	}

	return out
}

func forbidden(def *model.Definition, file model.File) string {
	self := strings.TrimSuffix(def.Package.ImportPath, "_test")
	if self == "" {
		return ""
	}

	if file.Package == "" || file.Package == strings.TrimSuffix(def.Package.Package, "_test") {
		return self
	}

	return ""
}

func decideFile(def *model.Definition, file model.File, declared map[string]bool, reached map[string][]string, idx Resolver, opts Options, forbid string) Decision {
	var decision Decision

	specs := file.ImportDecls.Free().Specs()
	kept := make([]model.ImportSpec, 0, len(specs))
	have := map[string]bool{}
	havePath := map[string]bool{}

	for _, spec := range file.ImportDecls {
		if !spec.Cgo() {
			continue
		}
		for _, pinned := range spec.Specs {
			havePath[pinned.Path] = true
			if ref := pinned.Ref(); ref != "" {
				have[ref] = true
			}
		}
	}

	guessing := false

	for _, spec := range specs {
		if to, ok := relocate(spec, idx); ok {
			decision.Moved = append(decision.Moved, Move{From: spec, To: to})
			spec = to
		}

		havePath[spec.Path] = true

		if spec.Blank() || spec.Dot() {
			kept = append(kept, spec)
			continue
		}

		ref, known := reachedBy(spec, idx)
		have[ref] = true
		guessing = guessing || !known

		if !known || file.UsesName(ref) {
			kept = append(kept, spec)
			continue
		}

		decision.Removed = append(decision.Removed, spec)
	}

	for _, name := range sortedKeys(reached) {
		if have[name] || declared[name] {
			continue
		}

		found := idx.Lookup(def, name)

		if guessing && found.Source == resolve.SourceModule {
			continue
		}

		if found.Found() && havePath[found.Path] {
			have[name] = true
			continue
		}

		if found.Found() && found.Path == forbid {
			have[name] = true
			continue
		}

		if !found.Found() {
			if guessing {
				continue
			}
			decision.Unresolved = append(decision.Unresolved, Unresolved{
				Name:       name,
				Symbols:    reached[name],
				Candidates: found.Candidates,
			})
			continue
		}

		spec := model.ImportSpec{Path: found.Path}
		if reached, _ := reachedBy(spec, idx); reached != name {
			spec.Name = name
		}

		have[name] = true
		kept = append(kept, spec)
		decision.Added = append(decision.Added, spec)
	}

	decision.Specs = Canonical(kept, opts)
	decision.Tail = file.ImportDecls.Free().Tail()
	return decision
}

func relocate(spec model.ImportSpec, idx Resolver) (model.ImportSpec, bool) {
	if idx == nil {
		return spec, false
	}

	found := idx.Moved(spec)
	if !found.Found() {
		return spec, false
	}

	moved := spec
	moved.Path = found.Path
	return moved, true
}

func reachedBy(spec model.ImportSpec, idx Resolver) (string, bool) {
	if spec.Name != "" {
		return spec.Name, true
	}
	if idx == nil {
		return model.BaseName(spec.Path), false
	}
	return idx.Name(spec.Path)
}

func Project(root *model.DocumentRoot) string {
	if root == nil || len(root.Modules) == 0 {
		return ""
	}

	shortest := root.Modules[0].Path
	for _, module := range root.Modules {
		if len(module.Path) < len(shortest) {
			shortest = module.Path
		}
	}

	return shortest
}

func sibling(root *model.DocumentRoot, def *model.Definition) *model.Definition {
	if root == nil {
		return nil
	}
	for _, other := range root.Packages {
		if !other.TestPackage && other.Package.Path == def.Package.Path {
			return other
		}
	}
	return nil
}

func declaredNames(def *model.Definition) map[string]bool {
	names := map[string]bool{}
	if def == nil {
		return names
	}
	for _, decl := range def.DeclarationList() {
		for _, name := range decl.GetNames() {
			if name != "" {
				names[name] = true
			}
		}
	}
	return names
}

func reachedNames(def *model.Definition) map[string]map[string][]string {
	out := map[string]map[string][]string{}

	record := func(file, name string, symbols []string) {
		if name == "" || len(symbols) == 0 {
			return
		}
		if out[file] == nil {
			out[file] = map[string][]string{}
		}
		out[file][name] = append(out[file][name], symbols...)
	}

	for _, decl := range def.DeclarationList() {
		for name, symbols := range decl.References {
			record(decl.File, name, symbols)
		}
		for name, symbols := range decl.Globals {
			record(decl.File, name, symbols)
		}
	}

	for _, names := range out {
		for name, symbols := range names {
			sort.Strings(symbols)
			names[name] = unique(symbols)
		}
	}

	return out
}

func sortedKeys(in map[string][]string) []string {
	keys := make([]string, 0, len(in))
	for key := range in {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func unique(sorted []string) []string {
	out := sorted[:0]
	for i, value := range sorted {
		if i == 0 || value != sorted[i-1] {
			out = append(out, value)
		}
	}
	return out
}
