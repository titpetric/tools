package godoc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/linters/godoc"
	"github.com/titpetric/tools/splint/model"
)

func TestLinterNone(t *testing.T) {
	pkg := model.Package{Package: "x", Path: "./x"}
	root := document(pkg, model.DeclarationList{
		{Kind: model.FuncKind, Name: "Open", File: "x.go", Line: 3, Doc: "Open reads a file."},
		{Kind: model.FuncKind, Name: "close", File: "x.go", Line: 8, Doc: "close releases it."},
	}, nil)

	linter := godoc.New()
	linter.Comments.Exported = comments.ExportedNone
	issues := lintWith(t, linter, root)

	require.Len(t, issues, 2)
	for _, issue := range issues {
		assert.Equal(t, godoc.RuleNone, issue.Rule)
	}
}

func TestLinterMarkdown(t *testing.T) {
	pkg := model.Package{Package: "x", Path: "./x"}
	root := document(pkg, model.DeclarationList{
		{Kind: model.FuncKind, Name: "Open", File: "x.go", Line: 3, Doc: "Open reads a file. \n"},
	}, nil)

	linter := godoc.New()
	linter.Comments.Exported = comments.ExportedMarkdown
	issues := lintWith(t, linter, root)

	require.Len(t, issues, 1)
	assert.Equal(t, godoc.RuleMarkdown, issues[0].Rule)
}

func TestLinterUnexportedPolicy(t *testing.T) {
	pkg := model.Package{Package: "x", Path: "./x"}
	root := document(pkg, model.DeclarationList{
		{Kind: model.FuncKind, Name: "open", File: "x.go", Line: 3, Doc: "open reads a file.\nIt returns an error."},
	}, nil)

	linter := godoc.New()
	linter.Comments.Unexported = comments.UnexportedKeep
	assert.Empty(t, lintWith(t, linter, root))

	linter.Comments.Unexported = comments.UnexportedOneLine
	assert.Len(t, lintWith(t, linter, root), 1)

	linter.Comments.Unexported = comments.UnexportedDelete
	assert.Len(t, lintWith(t, linter, root), 1)
}

func TestLinterTestsPolicy(t *testing.T) {
	pkg := model.Package{Package: "x", Path: "./x", TestPackage: true}
	root := document(pkg, model.DeclarationList{
		{Kind: model.FuncKind, Name: "TestOpen", File: "x_test.go", Line: 3, Doc: "TestOpen checks it.\nIt does more."},
	}, nil)

	linter := godoc.New()
	linter.Comments.Unexported = comments.UnexportedOneLine
	assert.Empty(t, lintWith(t, linter, root))

	linter.Comments.Tests = true
	assert.Len(t, lintWith(t, linter, root), 1)
}
