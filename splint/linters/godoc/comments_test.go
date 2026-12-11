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

func TestLinterNoneCoversMain(t *testing.T) {
	pkg := model.Package{Package: "main", Path: "./cmd/x"}
	root := document(pkg, model.DeclarationList{
		{Kind: model.FuncKind, Name: "main", File: "main.go", Line: 3, Doc: "main runs."},
	}, nil)

	linter := godoc.New()
	linter.Comments.Exported = comments.ExportedNone
	assert.Len(t, lintWith(t, linter, root), 1)
}

func TestLinterNoneCoversEveryComment(t *testing.T) {
	pkg := model.Package{Package: "x", Path: "./x", TestPackage: true}
	root := document(pkg, model.DeclarationList{
		{Kind: model.FuncKind, Name: "TestOpen", File: "x_test.go", Line: 3, Doc: "TestOpen checks."},
		{Kind: model.FuncKind, Name: "openHelper", File: "x_test.go", Line: 8, Doc: "openHelper checks."},
	}, nil)

	linter := godoc.New()
	linter.Comments.Exported = comments.ExportedNone
	assert.Empty(t, lintWith(t, linter, root))

	linter.Comments.Tests = true
	assert.Len(t, lintWith(t, linter, root), 2)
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

func TestLinterTestFilesNone(t *testing.T) {
	pkg := model.Package{Package: "x", Path: "./x", TestPackage: true}
	root := document(pkg, model.DeclarationList{
		{Kind: model.FuncKind, Name: "TestOpen", File: "x_test.go", Line: 3, Doc: "TestOpen checks."},
		{Kind: model.FuncKind, Name: "helper", File: "x_test.go", Line: 8, Doc: "helper checks."},
	}, nil)

	linter := godoc.New()
	linter.Comments.TestFiles = comments.TestFilesNone

	issues := lintWith(t, linter, root)
	require.Len(t, issues, 2)
	for _, issue := range issues {
		assert.Equal(t, godoc.RuleNone, issue.Rule)
	}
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
		{Kind: model.FuncKind, Name: "TestOpen", File: "x_test.go", Line: 3, Doc: "TestOpen checks it.\nIt does more.", Complexity: &model.Complexity{Lines: 3}},
	}, nil)

	linter := godoc.New()
	assert.Empty(t, lintWith(t, linter, root))

	linter.Comments.Tests = true
	issues := lintWith(t, linter, root)
	require.Len(t, issues, 1)
	assert.Equal(t, godoc.RuleOutweighs, issues[0].Rule)
}

func TestLinterNonePackageAndImports(t *testing.T) {
	pkg := model.Package{Package: "x", Path: "./x"}
	root := &model.DocumentRoot{Packages: model.DefinitionList{{
		Package: pkg,
		Doc:     "Package x.",
		DocLine: 1,
		DocFile: "doc.go",
		Files: model.FileList{{
			Name: "x.go",
			ImportDecls: model.ImportDeclList{{
				Line: 3, EndLine: 5, Block: true,
				Doc: "Imports.", DocLine: 2,
			}},
		}},
	}}}

	linter := godoc.New()
	linter.Comments.Exported = comments.ExportedNone
	issues := lintWith(t, linter, root)

	require.Len(t, issues, 2)
	assert.Equal(t, "x/doc.go", issues[0].Position.File)
	assert.Equal(t, 1, issues[0].Position.Line)
	assert.Equal(t, "x/x.go", issues[1].Position.File)
	assert.Equal(t, 2, issues[1].Position.Line)
}
