package refindex

import (
	"strings"

	"github.com/titpetric/tools/splint/model"
)

type Key struct {
	ImportPath string
	Symbol     string
}

type Ref struct {
	Decl *model.Declaration
	Pkg  model.Package

	Test bool
}

type Index struct {
	refs map[Key][]Ref
	seen map[Key]map[*model.Declaration]bool
}

func Build(root *model.DocumentRoot) *Index {
	ix := &Index{
		refs: map[Key][]Ref{},
		seen: map[Key]map[*model.Declaration]bool{},
	}

	product := map[string]string{}
	for _, def := range root.Packages {
		if !def.Package.TestPackage {
			product[def.Package.Path] = def.Package.ImportPath
		}
	}

	for _, def := range root.Packages {
		owner, known := product[def.Package.Path]
		if !known {
			owner = strings.TrimSuffix(def.Package.ImportPath, "_test")
		}

		all, _ := def.Imports.Map(def.Imports.All())

		for _, decl := range def.Funcs {
			ref := Ref{
				Decl: decl,
				Pkg:  def.Package,
				Test: decl.IsTestScope() || def.Package.TestPackage,
			}

			var file map[string]string
			if imports := def.Imports.Get(decl.File); len(imports) > 0 {
				file, _ = def.Imports.Map(imports)
			}

			for short, symbols := range decl.References {
				long, ok := file[short]
				if !ok {
					long, ok = all[short]
				}
				if !ok {
					continue
				}
				for _, symbol := range symbols {
					ix.add(Key{ImportPath: long, Symbol: symbol}, ref)
					if typeName, _, isMethod := strings.Cut(symbol, "."); isMethod {
						ix.add(Key{ImportPath: long, Symbol: typeName}, ref)
					}
				}
			}

			for name, symbols := range decl.Globals {
				ix.add(Key{ImportPath: owner, Symbol: name}, ref)
				for _, symbol := range symbols {
					ix.add(Key{ImportPath: owner, Symbol: name + "." + symbol}, ref)
				}
			}
		}
	}

	return ix
}

func (ix *Index) add(key Key, ref Ref) {
	if ix.seen[key] == nil {
		ix.seen[key] = map[*model.Declaration]bool{}
	}
	if ix.seen[key][ref.Decl] {
		return
	}
	ix.seen[key][ref.Decl] = true
	ix.refs[key] = append(ix.refs[key], ref)
}

func (ix *Index) Refs(key Key) []Ref {
	return ix.refs[key]
}

func (ix *Index) TestRefs(key Key) []Ref {
	var found []Ref
	for _, ref := range ix.refs[key] {
		if ref.Test {
			found = append(found, ref)
		}
	}
	return found
}

func (ix *Index) TestedDirect(key Key) bool {
	for _, ref := range ix.refs[key] {
		if ref.Test {
			return true
		}
	}
	return false
}

func (ix *Index) TestedTransitive(key Key) bool {
	return ix.transitive(key, map[Key]bool{})
}

func (ix *Index) transitive(key Key, walking map[Key]bool) bool {
	if walking[key] {
		return false
	}
	walking[key] = true

	for _, ref := range ix.refs[key] {
		if ref.Test {
			return true
		}
		caller := Key{ImportPath: ref.Pkg.ImportPath, Symbol: ref.Decl.Symbol()}
		if ix.transitive(caller, walking) {
			return true
		}
	}
	return false
}
