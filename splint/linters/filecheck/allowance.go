package filecheck

import (
	"github.com/titpetric/tools/splint/pathmatch"
)

type Allowance struct {
	Path string

	MaxLines int
}

type Allowances []Allowance

func (a Allowances) MaxLinesFor(path string, fallback int) int {
	for _, entry := range a {
		matched, err := pathmatch.Match(entry.Path, path)
		if err == nil && matched {
			return entry.MaxLines
		}
	}
	return fallback
}
