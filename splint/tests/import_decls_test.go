package tests_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/parsers/analyzer"
	"github.com/titpetric/tools/splint/parsers/simpleparser"
	"github.com/titpetric/tools/splint/pkg/splint"
)

const scattered = `package scattered

import (
	"fmt"

	// Postgres registers itself.
	_ "example.com/pq"
	json "encoding/json" // the alias repeats the path
	// A note belonging to no import at all.
)

import "strings"

// Encode writes v as JSON.
func Encode(v any) string {
	out, _ := json.Marshal(v)
	return fmt.Sprint(strings.TrimSpace(string(out)))
}
`

func TestImportDeclsAcrossParsers(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/scattered\n\ngo 1.27.0\n")
	write(t, filepath.Join(dir, "scattered.go"), scattered)

	options := splint.Options{SourcePath: dir, Pattern: ".", IncludeImports: true}

	ast, err := analyzer.New(options).Parse(context.Background())
	require.NoError(t, err)
	simple, err := simpleparser.New(options).Parse(context.Background())
	require.NoError(t, err)

	astFile := onlyFile(t, ast)
	simpleFile := onlyFile(t, simple)

	assert.Equal(t, astFile.ImportDecls, simpleFile.ImportDecls, "the two parsers read different import declarations")
	assert.Equal(t, astFile.Uses, simpleFile.Uses, "the two parsers read different uses")

	require.Len(t, astFile.ImportDecls, 2, "two import declarations, each kept apart")
	assert.True(t, astFile.ImportDecls[0].Block)
	assert.False(t, astFile.ImportDecls[1].Block)

	specs := astFile.ImportDecls.Specs()
	require.Len(t, specs, 4)

	assert.Equal(t, "fmt", specs[0].Path)
	assert.Equal(t, "", specs[0].Name)

	assert.Equal(t, "example.com/pq", specs[1].Path)
	assert.Equal(t, "_", specs[1].Name, "a blank import keeps its underscore")
	assert.Equal(t, "Postgres registers itself.", specs[1].Doc)
	assert.True(t, specs[1].Break, "the blank line above it is a group boundary")

	assert.Equal(t, "encoding/json", specs[2].Path)
	assert.Equal(t, "json", specs[2].Name, "an alias that repeats the path is still what the file wrote")
	assert.Equal(t, "the alias repeats the path", specs[2].Comment, "a comment is recorded with its markers trimmed, the way a doc comment is")

	assert.Equal(t, "strings", specs[3].Path)

	assert.Equal(t, "A note belonging to no import at all.", astFile.ImportDecls[0].Tail)
	assert.Equal(t, "", astFile.ImportDecls[1].Tail)

	assert.Equal(t, "scattered", astFile.Package)

	assert.Equal(t, []string{"fmt", "json", "strings"}, astFile.Uses)
}

func TestImportDeclsAreNotFilledUnlessAsked(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/scattered\n\ngo 1.27.0\n")
	write(t, filepath.Join(dir, "scattered.go"), scattered)

	options := splint.Options{SourcePath: dir, Pattern: "."}

	for _, parser := range []splint.Parser{analyzer.New(options), simpleparser.New(options)} {
		doc, err := parser.Parse(context.Background())
		require.NoError(t, err)

		file := onlyFile(t, doc)
		assert.Empty(t, file.ImportDecls)
		assert.Empty(t, file.Uses)
	}
}

func onlyFile(t *testing.T, doc *model.DocumentRoot) model.File {
	t.Helper()

	require.Len(t, doc.Packages, 1)
	require.Len(t, doc.Packages[0].Files, 1)
	return doc.Packages[0].Files[0]
}
