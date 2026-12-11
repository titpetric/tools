package comments

import (
	"fmt"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

type Exported string

const (
	ExportedGodoc Exported = "godoc"

	ExportedNone Exported = "none"

	ExportedMarkdown Exported = "markdown"
)

type Unexported string

const (
	UnexportedKeep Unexported = "keep"

	UnexportedOneLine Unexported = "one-line"

	UnexportedDelete Unexported = "delete"
)

type TestFiles string

const (
	TestFilesKeep TestFiles = "keep"

	TestFilesNone TestFiles = "none"
)

type Policy struct {
	Exported Exported

	Unexported Unexported

	TestFiles TestFiles

	Tests bool
}

func Default() Policy {
	return Policy{Exported: ExportedGodoc, Unexported: UnexportedKeep, TestFiles: TestFilesKeep}
}

func (p *Policy) Defaults() {
	if p.Exported == "" {
		p.Exported = ExportedGodoc
	}
	if p.Unexported == "" {
		p.Unexported = UnexportedKeep
	}
	if p.TestFiles == "" {
		p.TestFiles = TestFilesKeep
	}
}

func (p Policy) Validate() error {
	switch p.Exported {
	case "", ExportedGodoc, ExportedNone, ExportedMarkdown:
	default:
		return fmt.Errorf("comments.exported is %q, which is not godoc, none or markdown", p.Exported)
	}

	switch p.Unexported {
	case "", UnexportedKeep, UnexportedOneLine, UnexportedDelete:
	default:
		return fmt.Errorf("comments.unexported is %q, which is not keep, one-line or delete", p.Unexported)
	}

	switch p.TestFiles {
	case "", TestFilesKeep, TestFilesNone:
	default:
		return fmt.Errorf("comments.test-files is %q, which is not keep or none", p.TestFiles)
	}

	return nil
}

func (p Policy) Unset() bool {
	return p.Exported == "" && p.Unexported == "" && (p.TestFiles == "" || p.TestFiles == TestFilesKeep)
}

func (p Policy) DeletesAll() bool {
	return p.Exported == ExportedNone
}

func (p Policy) OneLine() bool {
	return p.Exported == ExportedGodoc
}

func (p Policy) Includes(d *model.Declaration) bool {
	if !d.IsTestScope() {
		return true
	}
	return p.Tests && IsTestFunction(d)
}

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
