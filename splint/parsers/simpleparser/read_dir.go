package simpleparser

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

// readDir reads one directory into its definitions.
//
// A directory holds one package and, when it has tests, the test half of it.
// The two are separate definitions because they are separate scopes: what a
// test declares is not part of what the package ships.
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

	// One definition per package scope: the package itself, then its tests.
	scopes := map[bool]*model.Definition{}

	// A package records one declaration per name, across all the files that declare
	// it. Two files each holding a blank "var _" declare the same name twice
	// and the package records it once. The same goes for init.
	seen := map[bool]map[string]bool{false: {}, true: {}}

	// The test files a constraint keeps out, which the package scope holds.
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
			// A file behind a build constraint this build does not meet is
			// one the toolchain never compiles. That file is not part of the
			// package a reader would see. A test file says it exists, and
			// under which constraint, when the options include the test facts.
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
			// A white box test compiles into the package it tests. The
			// listing names it the same. The scope differs. The parser names it
			// as one, the same as the ast parser records.
			def.Package.Package += "_test"
			def.Package.ImportPath += "_test"
		}
		def.Sort()
		defs = append(defs, def)
	}

	return defs, nil
}

// merge folds one parsed file into the definition of its package, dropping
// what the package has already recorded under the same name.
func merge(def *model.Definition, parsed *file, name string, seen map[string]bool) {
	// A package comment on more than one file leaves the last of them
	// standing, the same as the collector records: it assigns the doc of
	// every file it walks. The last file with a doc sets it.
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

// unseen returns the declarations the package has not recorded yet, and marks
// the rest as recorded.
//
// The package knows a declaration by its name alone. A blank "var _" is the same
// declaration in every file that writes one, and so is init. That is what the
// ast collector does with them. A document that listed them per file would
// not compare against one that did not.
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

// importPath is the path that importers use for a package: the module
// path plus the directory below the module root.
//
// A tree with no go.mod has no import path to report, since nothing can import
// what is not in a module.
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

// packagePath names a directory the way the model names a package path.
//
// The parser names a package of the root module from the root down,
// "." or "./frontend". A package of a module nested below takes its name from the
// root as well, but with no separator after the dot: "generic" is a module of
// its own under this root and its packages read ".generic" and ".generic/sub".
//
// The two shapes are a compatibility contract: documents already written
// spell them this way. One that spelled them differently would not
// compare against what is on disk.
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

// splitGlobals moves every reference the package does not import into Globals.
//
// The collector applies the same test the same way: a name that the package
// import table does not answer for is a local name, however it looked
// in the body. The table is package wide. The split waits until
// the parser has read every file of the package.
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
