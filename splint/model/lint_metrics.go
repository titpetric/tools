package model

import (
	"sort"
)

type LintMetrics struct {
	Files map[string]any `json:"Files,omitempty" yaml:"Files,omitempty"`

	Packages map[string]any `json:"Packages,omitempty" yaml:"Packages,omitempty"`
}

func NewLintMetrics() LintMetrics {
	return LintMetrics{
		Files:    map[string]any{},
		Packages: map[string]any{},
	}
}

func (m *LintMetrics) AddFile(path string, value any) {
	if m.Files == nil {
		m.Files = map[string]any{}
	}
	m.Files[path] = value
}

func (m *LintMetrics) AddPackage(importPath string, value any) {
	if m.Packages == nil {
		m.Packages = map[string]any{}
	}
	m.Packages[importPath] = value
}

func (m LintMetrics) Empty() bool {
	return len(m.Files) == 0 && len(m.Packages) == 0
}

func (m LintMetrics) FileKeys() []string    { return sortedKeys(m.Files) }
func (m LintMetrics) PackageKeys() []string { return sortedKeys(m.Packages) }

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
