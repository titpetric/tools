package model

import (
	"path"
	"strconv"
	"strings"
)

type Position struct {
	Package string `json:"Package,omitempty" yaml:"Package,omitempty"`

	File string `json:"File" yaml:"File"`

	Line int `json:"Line,omitempty" yaml:"Line,omitempty"`

	EndLine int `json:"EndLine,omitempty" yaml:"EndLine,omitempty"`
}

func (p Position) Path() string {
	return strings.TrimPrefix(path.Clean(p.File), "/")
}

func (p Position) Block() int {
	if p.EndLine > p.Line {
		return p.EndLine
	}
	return p.Line
}

func (p Position) String() string {
	where := path.Base(p.File)
	if p.Line > 0 {
		where += ":" + strconv.Itoa(p.Line)
	}
	if p.Package == "" {
		return where
	}
	return p.Package + ": " + where
}

func (p Position) Ref() string {
	if p.Line > 0 {
		return p.Path() + ":" + strconv.Itoa(p.Line)
	}
	return p.Path()
}
