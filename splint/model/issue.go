package model

import (
	"log/slog"
	"sort"
)

type Severity = slog.Level

const (
	SeverityDebug = slog.LevelDebug
	SeverityInfo  = slog.LevelInfo
	SeverityWarn  = slog.LevelWarn
	SeverityError = slog.LevelError
)

type Issue struct {
	Linter string `json:"Linter" yaml:"Linter"`
	Rule   string `json:"Rule,omitempty" yaml:"Rule,omitempty"`

	Severity Severity `json:"Severity" yaml:"Severity"`

	Position Position `json:"Position" yaml:"Position"`

	Symbol string `json:"Symbol,omitempty" yaml:"Symbol,omitempty"`

	Message string `json:"Message" yaml:"Message"`

	Attrs map[string]string `json:"Attrs,omitempty" yaml:"Attrs,omitempty"`
}

func (i Issue) RuleName() string {
	if i.Rule == "" {
		return i.Linter
	}
	return i.Linter + "/" + i.Rule
}

func (i Issue) Attr(key string) (string, bool) {
	value, ok := i.Attrs[key]
	return value, ok
}

func (i Issue) AttrKeys() []string {
	keys := make([]string, 0, len(i.Attrs))
	for key := range i.Attrs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
