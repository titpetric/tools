package imports_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/linters/imports"
	"github.com/titpetric/tools/splint/model"
)

// TestAPackageClauseNamesItsDirectory covers the move the import rules cannot
// see: a directory renamed and the package clause left naming where it was.
func TestAPackageClauseNamesItsDirectory(t *testing.T) {
	dir := clauseTree(t, map[string]string{
		"toolchain/testcmd/cover.go":      "package test\n\nfunc Cover() {}\n",
		"toolchain/testcmd/cover_test.go": "package test_test\n\nfunc TestCover() {}\n",
		"toolchain/ok/ok.go":              "package ok\n\nfunc Ok() {}\n",
		"toolchain/my-pkg/file.go":        "package other\n\nfunc Other() {}\n",
		"toolchain/run/main.go":           "package main\n\nfunc main() {}\n",
	})

	byRule := fixture(t, dir, nil)

	require.Len(t, byRule[imports.RulePackage], 2)
	reported := map[string]model.Issue{}
	for _, issue := range byRule[imports.RulePackage] {
		reported[issue.Position.Path()] = issue
	}

	plain := reported["toolchain/testcmd/cover.go"]
	assert.Equal(t, "test", plain.Symbol)
	assert.Equal(t, model.SeverityError, plain.Severity)
	assert.Contains(t, plain.Message, `"test"`)
	assert.Contains(t, plain.Message, `"testcmd"`)

	test := reported["toolchain/testcmd/cover_test.go"]
	assert.Equal(t, "test_test", test.Symbol)
	assert.Contains(t, test.Message, `"testcmd_test"`)

	for _, issue := range byRule[imports.RulePackage] {
		fix, ok := issue.Attr(imports.FixAttr)
		assert.True(t, ok, "%s carries no fix attribute", issue.Position.Path())
		assert.Equal(t, imports.FixCommand, fix)
	}
}

// clauseTree writes a temporary tree of files for the package clause rule.
func clauseTree(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	for name, source := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(source), 0o644))
	}
	return dir
}
