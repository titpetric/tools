package fix

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/model"
)

func TestCommentFix(t *testing.T) {
	fix := CommentFix{From: 3, To: 4, Mode: comments.UnexportedDelete}
	assert.Equal(t, 3, fix.From)
	assert.Equal(t, comments.UnexportedDelete, fix.Mode)
}

func TestPlan_AddComments(t *testing.T) {
	root := &model.DocumentRoot{
		Root: "/tree",
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
			Files:   model.FileList{{Name: "x.go"}},
			Funcs: model.DeclarationList{
				{Kind: model.FuncKind, Name: "Open", File: "x.go", Line: 5, Doc: "Open reads.\nIt returns.", DocLine: 3, DocEndLine: 4, Complexity: &model.Complexity{Lines: 3}},
			},
		}},
	}

	plan := &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedGodoc, Unexported: comments.UnexportedKeep})

	require.Len(t, plan.Files, 1)
	require.Len(t, plan.Files[0].CommentFixes, 1)
	assert.Equal(t, CommentFix{From: 3, To: 4, Mode: comments.UnexportedOneLine}, plan.Files[0].CommentFixes[0])
}

func TestPlan_AddCommentsUnset(t *testing.T) {
	root := &model.DocumentRoot{
		Root: "/tree",
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
			Files:   model.FileList{{Name: "x.go"}},
			Funcs: model.DeclarationList{
				{Kind: model.FuncKind, Name: "Open", File: "x.go", Line: 5, Doc: "Open reads.\nIt returns.", DocLine: 3, DocEndLine: 4, Complexity: &model.Complexity{Lines: 3}},
			},
		}},
	}

	plan := &Plan{}
	plan.AddComments(root, comments.Policy{})

	assert.Empty(t, plan.Files)
}

func TestPlan_AddCommentsTestFilesNone(t *testing.T) {
	root := &model.DocumentRoot{
		Root: "/tree",
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
			Files:   model.FileList{{Name: "x.go"}, {Name: "x_test.go", Test: true}},
		}},
	}

	plan := &Plan{}
	plan.AddComments(root, comments.Policy{TestFiles: comments.TestFilesNone})

	require.Len(t, plan.Files, 1)
	assert.Equal(t, "x/x_test.go", plan.Files[0].Name)
	assert.True(t, plan.Files[0].DeleteComments)
}

func TestPlan_AddCommentsDeletesAll(t *testing.T) {
	root := &model.DocumentRoot{
		Root: "/tree",
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
			Files:   model.FileList{{Name: "x.go"}, {Name: "x_test.go", Test: true}},
		}},
	}

	plan := &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedNone})
	require.Len(t, plan.Files, 1)
	assert.True(t, plan.Files[0].DeleteComments)
	assert.Equal(t, "x/x.go", plan.Files[0].Name)

	plan = &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedNone, Tests: true})
	require.Len(t, plan.Files, 2)
}

func TestPlan_AddCommentsTestFunction(t *testing.T) {
	root := &model.DocumentRoot{
		Root: "/tree",
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x", TestPackage: true},
			Files:   model.FileList{{Name: "x_test.go", Test: true}},
			Funcs: model.DeclarationList{
				{Kind: model.FuncKind, Name: "TestOpen", File: "x_test.go", Line: 5, Doc: "TestOpen checks.\nIt returns.", DocLine: 3, DocEndLine: 4, Complexity: &model.Complexity{Lines: 3}},
			},
		}},
	}

	plan := &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedGodoc, Unexported: comments.UnexportedKeep})
	assert.Empty(t, plan.Files)

	plan = &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedGodoc, Unexported: comments.UnexportedKeep, Tests: true})
	require.Len(t, plan.Files, 1)
	require.Len(t, plan.Files[0].CommentFixes, 1)
	assert.Equal(t, comments.UnexportedOneLine, plan.Files[0].CommentFixes[0].Mode)
}

func TestPlan_AddCommentsSkipsABlock(t *testing.T) {
	root := &model.DocumentRoot{
		Root: "/tree",
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
			Files:   model.FileList{{Name: "x.go"}},
			Consts: model.DeclarationList{
				{Kind: model.ConstKind, Names: []string{"A", "b"}, File: "x.go", Line: 5, Doc: "A and b.\nThey differ.", DocLine: 3, DocEndLine: 4, Complexity: &model.Complexity{Lines: 3}},
			},
		}},
	}

	plan := &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedGodoc, Unexported: comments.UnexportedKeep})
	assert.Empty(t, plan.Files)
}

func TestPlan_AddCommentsMain(t *testing.T) {
	root := &model.DocumentRoot{
		Root: "/tree",
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "main", ImportPath: "example.com/x", Path: "./cmd/x"},
			Files:   model.FileList{{Name: "main.go"}},
			Funcs: model.DeclarationList{
				{Kind: model.FuncKind, Name: "open", File: "main.go", Line: 5, Doc: "open reads.\nIt returns.", DocLine: 3, DocEndLine: 4},
			},
		}},
	}

	plan := &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedGodoc, Unexported: comments.UnexportedDelete})
	assert.Empty(t, plan.Files)

	plan = &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedNone})
	require.Len(t, plan.Files, 1)
	assert.True(t, plan.Files[0].DeleteComments)
}

func TestPlan_AddCommentsSkipsDocGo(t *testing.T) {
	root := &model.DocumentRoot{
		Root: "/tree",
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
			Files:   model.FileList{{Name: "doc.go"}},
			Funcs: model.DeclarationList{
				{Kind: model.FuncKind, Name: "open", File: "doc.go", Line: 5, Doc: "open reads.\nIt returns.", DocLine: 3, DocEndLine: 4},
			},
		}},
	}

	plan := &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedGodoc, Unexported: comments.UnexportedDelete})
	assert.Empty(t, plan.Files)
}

func TestPlan_AddCommentsUnexportedDelete(t *testing.T) {
	root := &model.DocumentRoot{
		Root: "/tree",
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
			Files:   model.FileList{{Name: "x.go"}},
			Funcs: model.DeclarationList{
				{Kind: model.FuncKind, Name: "open", File: "x.go", Line: 5, Doc: "open reads.", DocLine: 3, DocEndLine: 3},
			},
		}},
	}

	plan := &Plan{}
	plan.AddComments(root, comments.Policy{Exported: comments.ExportedGodoc, Unexported: comments.UnexportedDelete})

	require.Len(t, plan.Files, 1)
	require.Len(t, plan.Files[0].CommentFixes, 1)
	assert.Equal(t, comments.UnexportedDelete, plan.Files[0].CommentFixes[0].Mode)
}

func TestTrimOneLine(t *testing.T) {
	lines := []string{
		"// Open reads a file.",
		"// It returns an error.",
		"//",
		"//\texample()",
		"//go:generate stringer",
	}

	assert.Equal(t, []string{
		"// Open reads a file.",
		"//",
		"//\texample()",
		"//go:generate stringer",
	}, trimOneLine(lines))
}

func TestApplyCommentFixes(t *testing.T) {
	text := "package x\n\n// open reads.\n// It returns.\nfunc open() {}\n"
	out := applyCommentFixes(text, []CommentFix{{From: 3, To: 4, Mode: comments.UnexportedDelete}})

	assert.NotContains(t, out, "open reads")
	assert.Contains(t, out, "func open()")
}

func TestDeleteOrdinaryComments(t *testing.T) {
	src := `//go:build linux
// +build linux

// Package x.
package x

// Open reads.
func Open() {}

var _ = "// not a comment" // trailing
`
	out := deleteOrdinaryComments(src)

	assert.Contains(t, out, "//go:build linux")
	assert.Contains(t, out, "// +build linux")
	assert.NotContains(t, out, "Package x")
	assert.NotContains(t, out, "Open reads")
	assert.Contains(t, out, `"// not a comment"`)
	assert.NotContains(t, out, "trailing")
}

func TestDeleteOrdinaryCommentsCgo(t *testing.T) {
	src := `package x

/*
#include <stdio.h>
*/
import "C"

// Open reads.
func Open() {}
`
	out := deleteOrdinaryComments(src)

	assert.Contains(t, out, "#include <stdio.h>")
	assert.NotContains(t, out, "Open reads")
}

func TestDeleteOrdinaryCommentsKeepsLineDirective(t *testing.T) {
	src := `package x

//line generated.go:1
func Open() {}
`
	out := deleteOrdinaryComments(src)

	assert.Contains(t, out, "//line generated.go:1")
}

func TestTrimOneLineJoinsToTheSentenceEnd(t *testing.T) {
	lines := []string{
		"// RegisterSessionRoot installs the session classes with disk storage",
		"// rooted at dir. A nil root keeps the memory store.",
		"//",
		"// The rest is dropped.",
	}

	assert.Equal(t, []string{
		"// RegisterSessionRoot installs the session classes with disk storage rooted at dir. A nil root keeps the memory store.",
	}, trimOneLine(lines))
}

func TestTrimOneLineKeepsACompleteLine(t *testing.T) {
	lines := []string{
		"// Open reads the file.",
		"// It returns the bytes.",
	}

	assert.Equal(t, []string{"// Open reads the file."}, trimOneLine(lines))
}

func TestApplyFileComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.go")
	require.NoError(t, os.WriteFile(path, []byte("package x\n\n// open reads.\n// It returns.\nfunc open() {}\n"), 0o644))

	wrote, err := applyFile(FileFix{
		Path:         path,
		CommentFixes: []CommentFix{{From: 3, To: 4, Mode: comments.UnexportedDelete}},
	})
	require.NoError(t, err)
	assert.True(t, wrote)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "func open()")
	assert.NotContains(t, string(data), "open reads")
}

func TestApplyFileDeletesComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.go")
	require.NoError(t, os.WriteFile(path, []byte("//go:build linux\n\n// Package x.\npackage x\n\n// Open reads.\nfunc Open() {}\n"), 0o644))

	wrote, err := applyFile(FileFix{Path: path, DeleteComments: true})
	require.NoError(t, err)
	assert.True(t, wrote)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "//go:build linux")
	assert.NotContains(t, string(data), "Package x")
	assert.NotContains(t, string(data), "Open reads")
}
