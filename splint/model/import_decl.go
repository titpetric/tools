package model

import (
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type ImportSpec struct {
	Name string `json:"Name,omitempty" yaml:"Name,omitempty"`

	Path string `json:"Path" yaml:"Path"`

	Doc     string `json:"Doc,omitempty" yaml:"Doc,omitempty"`
	Comment string `json:"Comment,omitempty" yaml:"Comment,omitempty"`

	Line int `json:"Line,omitempty" yaml:"Line,omitempty"`

	Break bool `json:"Break,omitempty" yaml:"Break,omitempty"`
}

func (s ImportSpec) Literal() string {
	quoted := strconv.Quote(s.Path)
	if s.Name == "" {
		return quoted
	}
	return s.Name + " " + quoted
}

func (s ImportSpec) Blank() bool {
	return s.Name == "_"
}

func (s ImportSpec) Dot() bool {
	return s.Name == "."
}

func (s ImportSpec) Ref() string {
	switch s.Name {
	case "_", ".":
		return ""
	case "":
		return BaseName(s.Path)
	}
	return s.Name
}

func IsPackageName(name string) bool {
	if name == "" {
		return false
	}

	for i, r := range name {
		switch {
		case r == '_' || unicode.IsLetter(r):
		case i > 0 && unicode.IsDigit(r):
		default:
			return false
		}
	}

	return true
}

func BaseName(path string) string {
	trimmed := majorVersion.ReplaceAllString(path, "")
	if index := strings.LastIndexByte(trimmed, '/'); index >= 0 {
		trimmed = trimmed[index+1:]
	}
	return idiomatic(dottedVersion.ReplaceAllString(trimmed, ""))
}

func idiomatic(name string) string {
	for _, trimmed := range []string{strings.TrimPrefix(name, "go-"), strings.TrimSuffix(name, "-go")} {
		if trimmed != name && IsPackageName(trimmed) {
			return trimmed
		}
	}
	return name
}

type ImportDecl struct {
	Line    int `json:"Line" yaml:"Line"`
	EndLine int `json:"EndLine" yaml:"EndLine"`

	Block bool `json:"Block,omitempty" yaml:"Block,omitempty"`

	Doc     string `json:"Doc,omitempty" yaml:"Doc,omitempty"`
	DocLine int    `json:"DocLine,omitempty" yaml:"DocLine,omitempty"`

	Specs []ImportSpec `json:"Specs,omitempty" yaml:"Specs,omitempty"`

	Tail string `json:"Tail,omitempty" yaml:"Tail,omitempty"`
}

func (d ImportDecl) Cgo() bool {
	for _, spec := range d.Specs {
		if spec.Path == "C" {
			return true
		}
	}
	return false
}

type ImportDeclList []ImportDecl

func (l ImportDeclList) Free() ImportDeclList {
	if len(l) == 0 {
		return nil
	}

	free := make(ImportDeclList, 0, len(l))
	for _, decl := range l {
		if !decl.Cgo() {
			free = append(free, decl)
		}
	}

	return free
}

func (l ImportDeclList) Specs() []ImportSpec {
	var specs []ImportSpec
	for _, decl := range l {
		specs = append(specs, decl.Specs...)
	}
	return specs
}

func (l ImportDeclList) Tail() string {
	var tails []string

	for i, decl := range l {
		if i > 0 && decl.Doc != "" {
			tails = append(tails, decl.Doc)
		}
		if decl.Tail != "" {
			tails = append(tails, decl.Tail)
		}
	}

	return strings.Join(tails, "\n")
}

func (l ImportDeclList) Named(name string) (ImportSpec, bool) {
	for _, decl := range l {
		for _, spec := range decl.Specs {
			if spec.Ref() == name {
				return spec, true
			}
		}
	}
	return ImportSpec{}, false
}

func (l ImportDeclList) Refs() []string {
	var names []string
	for _, spec := range l.Specs() {
		if ref := spec.Ref(); ref != "" {
			names = append(names, ref)
		}
	}
	sort.Strings(names)
	return names
}
