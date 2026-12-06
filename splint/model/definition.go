package model

import (
	"sort"
	"strings"
)

// Definition holds all symbols defined for a Package.
type Definition struct {
	Package `yaml:",inline"`

	Doc string `json:"Doc,omitempty" yaml:"Doc,omitempty"`

	// DocLine is the line the package doc opens on, and DocFile the file it is
	// in. Both are zero for a package with no doc comment.
	DocLine int    `json:"DocLine,omitempty" yaml:"DocLine,omitempty"`
	DocFile string `json:"DocFile,omitempty" yaml:"DocFile,omitempty"`

	// Module is the go.mod the package belongs to. It repeats on every
	// definition of the same module and lives in no single place, because
	// the model is a flat list of packages with no entry to hang it off, and
	// a definition that travels alone still has to say what it builds against.
	// Module stays nil for a package extracted from a tree holding no go.mod.
	Module *Module `json:"Module,omitempty" yaml:"Module,omitempty"`

	// Files are the files of the package, in name order, whether they
	// declare anything or not.
	Files FileList `json:"Files,omitempty" yaml:"Files,omitempty"`

	Imports StringSet `json:"Imports,omitempty" yaml:"Imports,omitempty"`

	// Excluded are the test files of the directory a build constraint keeps
	// out of this build, keyed by filename, each with the constraint as the
	// file writes it: "integration" for a file opening on
	// "//go:build integration". The package scope holds them. The test
	// scope does when the directory has no package separate. The parse
	// fills them when its options include the test facts.
	//
	// Nothing else of such a file is in the document. The toolchain does not
	// compile it. Its declarations are not part of the package a reader
	// sees; the name and the constraint say the file exists and why the build leaves it out.
	Excluded StringSet `json:"Excluded,omitempty" yaml:"Excluded,omitempty"`

	InitCount int `json:"InitCount,omitempty" yaml:"InitCount,omitempty"`

	Types  DeclarationList `json:"Types,omitempty" yaml:"Types,omitempty"`
	Consts DeclarationList `json:"Consts,omitempty" yaml:"Consts,omitempty"`
	Vars   DeclarationList `json:"Vars,omitempty" yaml:"Vars,omitempty"`
	Funcs  DeclarationList `json:"Funcs,omitempty" yaml:"Funcs,omitempty"`
}

// DeclarationList merges all the declarations together.
func (d *Definition) DeclarationList() DeclarationList {
	allDecls := DeclarationList{}
	allDecls.Append(d.Consts...)
	allDecls.Append(d.Vars...)
	allDecls.Append(d.Types...)
	allDecls.Append(d.Funcs...)
	return allDecls
}

// Sort will sort the inner types so they have a stable order.
func (d *Definition) Sort() {
	sort.Slice(d.Files, func(i, j int) bool { return d.Files[i].Name < d.Files[j].Name })
	d.Types.Sort()
	d.Vars.Sort()
	d.Consts.Sort()
	d.Funcs.Sort()
}

// Order lists types, funcs, vars and consts, in that order.
func (d *Definition) Order() DeclarationList {
	count := len(d.Types) + len(d.Funcs) + len(d.Vars) + len(d.Consts)
	result := make([]*Declaration, 0, count)

	result = append(result, d.Types...)
	result = append(result, d.Funcs...)
	result = append(result, d.Vars...)
	result = append(result, d.Consts...)
	return DeclarationList(result)
}

// ClearSource drops the source of every declaration.
func (d *Definition) ClearSource() {
	d.Types.ClearSource()
	d.Vars.ClearSource()
	d.Consts.ClearSource()
	d.Funcs.ClearSource()
}

// ClearTestFiles drops what the _test.go files hold.
func (d *Definition) ClearTestFiles() {
	for filename := range d.Imports {
		if strings.HasSuffix(filename, "_test.go") {
			delete(d.Imports, filename)
		}
	}
	d.Files = d.Files.Filter(func(f File) bool { return !f.Test })
	d.Types.ClearTestFiles()
	d.Vars.ClearTestFiles()
	d.Consts.ClearTestFiles()
	d.Funcs.ClearTestFiles()
}

// ClearNonTestFiles keeps only what the _test.go files hold.
func (d *Definition) ClearNonTestFiles() {
	for filename := range d.Imports {
		if !strings.HasSuffix(filename, "_test.go") {
			delete(d.Imports, filename)
		}
	}
	d.Files = d.Files.Filter(func(f File) bool { return f.Test })
	d.Types.ClearNonTestFiles()
	d.Vars.ClearNonTestFiles()
	d.Consts.ClearNonTestFiles()
	d.Funcs.ClearNonTestFiles()
}

// Fill sets the imports of its file on each declaration.
func (d *Definition) Fill() {
	for _, decl := range d.Order() {
		decl.Imports = d.getImports(decl)
	}
}

// Merge folds another definition of the same package into this one.
func (d *Definition) Merge(in *Definition) {
	d.TestPackage = d.TestPackage || in.TestPackage

	// Both sides are the same package. They are the same module. Only the
	// side that has one can contribute it.
	if d.Module == nil {
		d.Module = in.Module
	}

	for k, v := range in.Imports {
		d.Imports.Add(k, v...)
	}
	for k, v := range in.Excluded {
		d.Excluded.Add(k, v...)
	}

	for _, file := range in.Files {
		if _, known := d.Files.Find(file.Name); !known {
			d.Files = append(d.Files, file)
		}
	}

	d.Types.AppendUnique(in.Types...)
	d.Funcs.AppendUnique(in.Funcs...)
	d.Vars.AppendUnique(in.Vars...)
	d.Consts.AppendUnique(in.Consts...)

	// this line makes the definitions omit Sort :/
	// ... solved by adding the sort in the
	// AppendUnique above, but Definition should keep
	// the Sort symbol.

	// d.Sort()
}

func (d *Definition) getImports(decl *Declaration) []string {
	return d.Imports.Get(decl.File)
}
