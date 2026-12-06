package model

import (
	"sort"
	"strings"
)

type Definition struct {
	Package `yaml:",inline"`

	Doc string `json:"Doc,omitempty" yaml:"Doc,omitempty"`

	DocLine int    `json:"DocLine,omitempty" yaml:"DocLine,omitempty"`
	DocFile string `json:"DocFile,omitempty" yaml:"DocFile,omitempty"`

	Module *Module `json:"Module,omitempty" yaml:"Module,omitempty"`

	Files FileList `json:"Files,omitempty" yaml:"Files,omitempty"`

	Imports StringSet `json:"Imports,omitempty" yaml:"Imports,omitempty"`

	Excluded StringSet `json:"Excluded,omitempty" yaml:"Excluded,omitempty"`

	InitCount int `json:"InitCount,omitempty" yaml:"InitCount,omitempty"`

	Types  DeclarationList `json:"Types,omitempty" yaml:"Types,omitempty"`
	Consts DeclarationList `json:"Consts,omitempty" yaml:"Consts,omitempty"`
	Vars   DeclarationList `json:"Vars,omitempty" yaml:"Vars,omitempty"`
	Funcs  DeclarationList `json:"Funcs,omitempty" yaml:"Funcs,omitempty"`
}

func (d *Definition) DeclarationList() DeclarationList {
	allDecls := DeclarationList{}
	allDecls.Append(d.Consts...)
	allDecls.Append(d.Vars...)
	allDecls.Append(d.Types...)
	allDecls.Append(d.Funcs...)
	return allDecls
}

func (d *Definition) Sort() {
	sort.Slice(d.Files, func(i, j int) bool { return d.Files[i].Name < d.Files[j].Name })
	d.Types.Sort()
	d.Vars.Sort()
	d.Consts.Sort()
	d.Funcs.Sort()
}

func (d *Definition) Order() DeclarationList {
	count := len(d.Types) + len(d.Funcs) + len(d.Vars) + len(d.Consts)
	result := make([]*Declaration, 0, count)

	result = append(result, d.Types...)
	result = append(result, d.Funcs...)
	result = append(result, d.Vars...)
	result = append(result, d.Consts...)
	return DeclarationList(result)
}

func (d *Definition) ClearSource() {
	d.Types.ClearSource()
	d.Vars.ClearSource()
	d.Consts.ClearSource()
	d.Funcs.ClearSource()
}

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

func (d *Definition) Fill() {
	for _, decl := range d.Order() {
		decl.Imports = d.getImports(decl)
	}
}

func (d *Definition) Merge(in *Definition) {
	d.TestPackage = d.TestPackage || in.TestPackage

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

}

func (d *Definition) getImports(decl *Declaration) []string {
	return d.Imports.Get(decl.File)
}
