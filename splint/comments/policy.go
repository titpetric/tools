// Package comments states the house policy for the comments a tree keeps.
//
// The policy names the style of an exported doc comment, what an unexported
// function may hold, and whether the test functions answer to the same rules.
// The linter and the fixer both read it. A finding and the rewrite that clears
// it then come from one statement.
package comments

import (
	"fmt"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

// Exported is the style a tree keeps for a doc comment a consumer reads.
type Exported string

// The styles an exported doc comment may take.
const (
	// ExportedGodoc opens on the symbol, ends in punctuation and runs to one
	// prose line.
	ExportedGodoc Exported = "godoc"

	// ExportedNone allows no comment at all.
	ExportedNone Exported = "none"

	// ExportedMarkdown requires canonical markdown and is never rewritten.
	ExportedMarkdown Exported = "markdown"
)

// Unexported is what a tree keeps above an unexported function.
type Unexported string

// The rules an unexported comment may answer to.
const (
	// UnexportedKeep leaves the comment alone.
	UnexportedKeep Unexported = "keep"

	// UnexportedOneLine keeps the first prose line and drops the rest.
	UnexportedOneLine Unexported = "one-line"

	// UnexportedDelete allows no comment.
	UnexportedDelete Unexported = "delete"
)

// Policy is the house rule for comments.
type Policy struct {
	// Exported is godoc, none or markdown.
	Exported Exported

	// Unexported is keep, one-line or delete.
	Unexported Unexported

	// Tests covers Test, Benchmark, Fuzz and Example functions in _test.go
	// files, which the godoc linter otherwise skips.
	Tests bool
}

// Default is the policy of a tree stating none: godoc comments on exported
// symbols, unexported comments left alone, tests outside the policy.
func Default() Policy {
	return Policy{Exported: ExportedGodoc, Unexported: UnexportedKeep}
}

// Defaults fills an empty policy with the default of each field.
func (p *Policy) Defaults() {
	if p.Exported == "" {
		p.Exported = ExportedGodoc
	}
	if p.Unexported == "" {
		p.Unexported = UnexportedKeep
	}
}

// Validate refuses a style no rule implements, naming the key.
func (p Policy) Validate() error {
	switch p.Exported {
	case ExportedGodoc, ExportedNone, ExportedMarkdown:
	default:
		return fmt.Errorf("comments.exported is %q, which is not godoc, none or markdown", p.Exported)
	}

	switch p.Unexported {
	case UnexportedKeep, UnexportedOneLine, UnexportedDelete:
	default:
		return fmt.Errorf("comments.unexported is %q, which is not keep, one-line or delete", p.Unexported)
	}

	return nil
}

// DeletesAll reports a policy that allows no ordinary comment anywhere.
func (p Policy) DeletesAll() bool {
	return p.Exported == ExportedNone
}

// OneLine reports the godoc style, which caps a comment at one prose line.
func (p Policy) OneLine() bool {
	return p.Exported == ExportedGodoc
}

// Includes reports whether the policy covers a declaration, tests included only when named.
func (p Policy) Includes(d *model.Declaration) bool {
	if !d.IsTestScope() {
		return true
	}
	return p.Tests && IsTestFunction(d)
}

// IsTestFunction reports a Test, Benchmark, Fuzz or Example function.
func IsTestFunction(d *model.Declaration) bool {
	if d.Kind != model.FuncKind {
		return false
	}
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if strings.HasPrefix(d.Name, prefix) {
			return true
		}
	}
	return false
}
