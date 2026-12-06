package simpleparser

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func (p *Parser) readDir(root, moduleDir, modulePath, dir string) (model.DefinitionList, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		if strings.HasSuffix(name, "_test.go") && !p.options.IncludeTests {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)

	scopes := map[bool]*model.Definition{}

	seen := map[bool]map[string]bool{false: {}, true: {}}

	var excluded model.StringSet

	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}

		src := newSource(name, data)
		parsed := scan(src)
		if parsed.Package == "" {
			continue
		}
		if !Included(name, data) {
			if expr := model.BuildConstraint(data); expr != "" && p.options.IncludeTestFacts && strings.HasSuffix(name, "_test.go") {
				excluded.Add(name, expr)
			}
			continue
		}

		isTest := strings.HasSuffix(name, "_test.go")
		def := scopes[isTest]
		if def == nil {
			importPath := importPath(modulePath, moduleDir, dir)
			def = &model.Definition{
				Package: model.Package{
					ID:          importPath,
					Package:     strings.TrimSuffix(parsed.Package, "_test"),
					ImportPath:  importPath,
					Path:        packagePath(root, moduleDir, dir),
					TestPackage: isTest,
				},
				Imports: model.NewStringSet(),
			}
			scopes[isTest] = def
		}

		entry := model.File{
			Name:      name,
			Lines:     src.codeLines(),
			Size:      len(data),
			Generated: src.generated(),
			Test:      isTest,
		}
		if p.options.IncludeImports {
			entry.Package = parsed.Package
			entry.Directives = model.HasLineDirectives(src.lines)
			entry.ImportDecls = parsed.ImportDecls
			entry.Uses = uses(src)
		}
		def.Files = append(def.Files, entry)

		merge(def, parsed, name, seen[isTest])
	}

	if def := scopes[false]; def != nil {
		def.Excluded = excluded
	} else if def := scopes[true]; def != nil {
		def.Excluded = excluded
	}

	defs := make(model.DefinitionList, 0, len(scopes))
	for _, isTest := range []bool{false, true} {
		def, ok := scopes[isTest]
		if !ok {
			continue
		}
		splitGlobals(def)
		if isTest {
			def.Package.Package += "_test"
			def.Package.ImportPath += "_test"
		}
		def.Sort()
		defs = append(defs, def)
	}

	return defs, nil
}

func merge(def *model.Definition, parsed *file, name string, seen map[string]bool) {
	if parsed.Doc != "" {
		def.Doc = parsed.Doc
		def.DocLine = parsed.DocLine
		def.DocFile = name
	}
	for _, literal := range parsed.Imports {
		def.Imports.Add(name, literal)
	}

	def.Types = append(def.Types, unseen(parsed.Types, seen, "decl")...)
	def.Consts = append(def.Consts, unseen(parsed.Consts, seen, "decl")...)
	def.Vars = append(def.Vars, unseen(parsed.Vars, seen, "decl")...)
	def.Funcs = append(def.Funcs, unseen(parsed.Funcs, seen, "func")...)
}

func unseen(decls model.DeclarationList, seen map[string]bool, scope string) model.DeclarationList {
	kept := make(model.DeclarationList, 0, len(decls))

	for _, decl := range decls {
		key := scope + ":" + decl.Symbol()
		if seen[key] {
			continue
		}
		seen[key] = true
		kept = append(kept, decl)
	}

	return kept
}

func importPath(modulePath, moduleDir, dir string) string {
	if modulePath == "" {
		return ""
	}

	rel, err := filepath.Rel(moduleDir, dir)
	if err != nil || rel == "." {
		return modulePath
	}
	return modulePath + "/" + filepath.ToSlash(rel)
}

func packagePath(root, moduleDir, dir string) string {
	if moduleDir == "" || moduleDir == root {
		rel, err := filepath.Rel(root, dir)
		if err != nil || rel == "." {
			return "."
		}
		return "./" + filepath.ToSlash(rel)
	}

	moduleRel, err := filepath.Rel(root, moduleDir)
	if err != nil {
		return "."
	}
	packageRel, err := filepath.Rel(moduleDir, dir)
	if err != nil || packageRel == "." {
		packageRel = ""
	}

	return "." + filepath.ToSlash(filepath.Join(moduleRel, packageRel))
}

func splitGlobals(def *model.Definition) {
	imports, _ := def.Imports.Map(def.Imports.All())

	for _, decl := range def.DeclarationList() {
		for name, symbols := range decl.References {
			if _, ok := imports[name]; ok {
				continue
			}
			if decl.Globals == nil {
				decl.Globals = model.NewStringSet()
			}
			decl.Globals.Add(name, symbols...)
			delete(decl.References, name)
		}
		if len(decl.References) == 0 {
			decl.References = nil
		}
	}
}
