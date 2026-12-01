package fix

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/importfmt"
	"github.com/titpetric/tools/splint/parsers/simpleparser"
	"github.com/titpetric/tools/splint/pkg/splint"
)

// packageTree writes one file into a directory of a temporary tree and returns the tree.
func packageTree(t *testing.T, dir, name, source string) string {
	t.Helper()

	root := t.TempDir()
	target := filepath.Join(root, filepath.FromSlash(dir))
	require.NoError(t, os.MkdirAll(target, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(target, name), []byte(source), 0o644))
	return root
}

// packagePlan parses a tree and works out what the fixer would write.
func packagePlan(t *testing.T, root string) *Plan {
	t.Helper()

	options := splint.Options{
		SourcePath:     root,
		Pattern:        "./...",
		IncludeTests:   true,
		IncludeImports: true,
	}

	document, err := simpleparser.New(options).Parse(context.Background())
	require.NoError(t, err)
	return Build(document, importfmt.NewOptions(), nil)
}

// TestPackageFixRenamesAMovedDirectory covers the real case: a directory moved
// and the package clause left naming where it was.
func TestPackageFixRenamesAMovedDirectory(t *testing.T) {
	root := packageTree(t, "toolchain/testcmd", "cover.go", "package test\n\nfunc Cover() {}\n")

	plan := packagePlan(t, root)
	require.Len(t, plan.Files, 1)
	require.NotNil(t, plan.Files[0].Package)
	assert.Equal(t, PackageFix{From: "test", To: "testcmd"}, *plan.Files[0].Package)

	rewritten, _, err := Apply(plan)
	require.NoError(t, err)
	assert.Equal(t, []string{"toolchain/testcmd/cover.go"}, rewritten)
	assert.Equal(t, "package testcmd\n\nfunc Cover() {}\n", read(t, filepath.Join(root, "toolchain", "testcmd", "cover.go")))
}

// TestPackageFixRenamesTheExternalTestPackage covers a second package clause in
// one directory: the external test package takes the directory name and keeps
// its _test suffix.
func TestPackageFixRenamesTheExternalTestPackage(t *testing.T) {
	root := packageTree(t, "toolchain/testcmd", "cover_test.go", "package test_test\n\nfunc TestCover() {}\n")

	plan := packagePlan(t, root)
	require.Len(t, plan.Files, 1)
	require.NotNil(t, plan.Files[0].Package)
	assert.Equal(t, PackageFix{From: "test_test", To: "testcmd_test"}, *plan.Files[0].Package)

	rewritten, _, err := Apply(plan)
	require.NoError(t, err)
	assert.Equal(t, []string{"toolchain/testcmd/cover_test.go"}, rewritten)
	assert.Equal(t, "package testcmd_test\n\nfunc TestCover() {}\n", read(t, filepath.Join(root, "toolchain", "testcmd", "cover_test.go")))
}

// TestPackageFixLeavesAnAlreadyCorrectClause covers the file the rule has
// nothing to write into.
func TestPackageFixLeavesAnAlreadyCorrectClause(t *testing.T) {
	root := packageTree(t, "toolchain/testcmd", "cover.go", "package testcmd\n\nfunc Cover() {}\n")

	plan := packagePlan(t, root)
	assert.Empty(t, plan.Files, "a clause naming its directory is not a rewrite")

	rewritten, formatted, err := Apply(plan)
	require.NoError(t, err)
	assert.Empty(t, rewritten)
	assert.Empty(t, formatted)
	assert.Equal(t, "package testcmd\n\nfunc Cover() {}\n", read(t, filepath.Join(root, "toolchain", "testcmd", "cover.go")))
}

// TestPackageFixSkipsADirectoryGoCannotName covers the narrow half: a
// directory the rule cannot name a package after is left alone.
func TestPackageFixSkipsADirectoryGoCannotName(t *testing.T) {
	tests := []struct {
		name   string
		dir    string
		source string
	}{
		{name: "a hyphen", dir: "toolchain/my-pkg", source: "package mypkg\n"},
		{name: "a keyword", dir: "toolchain/type", source: "package old\n"},
		{name: "a major version", dir: "toolchain/v2", source: "package old\n"},
		{name: "a command", dir: "toolchain/run", source: "package main\n"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := packageTree(t, test.dir, "file.go", test.source)

			plan := packagePlan(t, root)
			for _, file := range plan.Files {
				assert.Nil(t, file.Package, "%s was rewritten to name its directory", test.dir)
			}
		})
	}
}

// TestRenamePackageClauseKeepsTheComment covers the edit: the identifier
// changes and the rest of the line, a comment included, stays as it was.
func TestRenamePackageClauseKeepsTheComment(t *testing.T) {
	out, ok := renamePackageClause("package old // keep me\n\nfunc F() {}\n", PackageFix{From: "old", To: "new"})
	require.True(t, ok)
	assert.Equal(t, "package new // keep me\n\nfunc F() {}\n", out)

	// A file that changed since the parse is not rewritten to a name the
	// clause no longer holds.
	out, ok = renamePackageClause("package other\n", PackageFix{From: "old", To: "new"})
	assert.False(t, ok)
	assert.Equal(t, "package other\n", out)
}
