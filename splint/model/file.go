package model

import (
	"strings"
)

type File struct {
	Name string `json:"Name" yaml:"Name"`

	Lines int `json:"Lines" yaml:"Lines"`
	Size  int `json:"Size" yaml:"Size"`

	Generated bool `json:"Generated,omitempty" yaml:"Generated,omitempty"`

	Test bool `json:"Test,omitempty" yaml:"Test,omitempty"`

	Directives bool `json:"Directives,omitempty" yaml:"Directives,omitempty"`

	Package string `json:"Package,omitempty" yaml:"Package,omitempty"`

	ImportDecls ImportDeclList `json:"ImportDecls,omitempty" yaml:"ImportDecls,omitempty"`

	Uses []string `json:"Uses,omitempty" yaml:"Uses,omitempty"`
}

func HasLineDirectives(lines []string) bool {
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "//line ") || strings.HasPrefix(trimmed, "/*line ") {
			return true
		}
	}
	return false
}

func BuildConstraint(source []byte) string {
	for _, line := range strings.Split(string(source), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "package ") {
			return ""
		}
		if expr, ok := strings.CutPrefix(trimmed, "//go:build "); ok {
			return strings.TrimSpace(expr)
		}
	}
	return ""
}

func (f File) UsesName(name string) bool {
	for _, use := range f.Uses {
		if use == name {
			return true
		}
	}
	return false
}

func (f File) Base() string {
	name := strings.TrimSuffix(f.Name, ".go")
	return strings.TrimSuffix(name, "_test")
}

type FileList []File

func (l FileList) Find(name string) (File, bool) {
	for _, file := range l {
		if file.Name == name {
			return file, true
		}
	}
	return File{}, false
}

func (l FileList) Lines() int {
	total := 0
	for _, file := range l {
		total += file.Lines
	}
	return total
}

func (l FileList) Filter(match func(File) bool) FileList {
	var kept FileList
	for _, file := range l {
		if match(file) {
			kept = append(kept, file)
		}
	}
	return kept
}
