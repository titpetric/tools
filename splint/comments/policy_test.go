package comments_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/model"
)

func TestExported(t *testing.T) {
	assert.Equal(t, "godoc", string(comments.ExportedGodoc))
	assert.Equal(t, "none", string(comments.ExportedNone))
	assert.Equal(t, "markdown", string(comments.ExportedMarkdown))
}

func TestUnexported(t *testing.T) {
	assert.Equal(t, "keep", string(comments.UnexportedKeep))
	assert.Equal(t, "one-line", string(comments.UnexportedOneLine))
	assert.Equal(t, "delete", string(comments.UnexportedDelete))
}

func TestTestFiles(t *testing.T) {
	assert.Equal(t, "keep", string(comments.TestFilesKeep))
	assert.Equal(t, "none", string(comments.TestFilesNone))
}

func TestPolicy(t *testing.T) {
	policy := comments.Default()
	require.NoError(t, policy.Validate())
	assert.Equal(t, comments.ExportedGodoc, policy.Exported)
	assert.Equal(t, comments.UnexportedKeep, policy.Unexported)
	assert.Equal(t, comments.TestFilesKeep, policy.TestFiles)
	assert.False(t, policy.Tests)
}

func TestDefault(t *testing.T) {
	assert.Equal(t, comments.Policy{
		Exported:   comments.ExportedGodoc,
		Unexported: comments.UnexportedKeep,
		TestFiles:  comments.TestFilesKeep,
	}, comments.Default())
}

func TestPolicy_Defaults(t *testing.T) {
	var policy comments.Policy
	policy.Defaults()
	assert.Equal(t, comments.Default(), policy)

	policy = comments.Policy{Exported: comments.ExportedNone, Unexported: comments.UnexportedDelete, TestFiles: comments.TestFilesNone}
	policy.Defaults()
	assert.Equal(t, comments.ExportedNone, policy.Exported)
	assert.Equal(t, comments.UnexportedDelete, policy.Unexported)
	assert.Equal(t, comments.TestFilesNone, policy.TestFiles)
}

func TestPolicy_Validate(t *testing.T) {
	for _, policy := range []comments.Policy{
		{},
		{Exported: comments.ExportedGodoc},
		{Unexported: comments.UnexportedDelete},
		{TestFiles: comments.TestFilesNone},
		comments.Default(),
		{Exported: comments.ExportedNone, Unexported: comments.UnexportedDelete},
		{Exported: comments.ExportedMarkdown, Unexported: comments.UnexportedOneLine},
	} {
		require.NoError(t, policy.Validate())
	}

	err := comments.Policy{Exported: "other", Unexported: comments.UnexportedKeep}.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "comments.exported")

	err = comments.Policy{Exported: comments.ExportedGodoc, Unexported: "other"}.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "comments.unexported")
}

func TestPolicy_Unset(t *testing.T) {
	assert.True(t, comments.Policy{}.Unset())
	assert.True(t, comments.Policy{Tests: true}.Unset())
	assert.True(t, comments.Policy{TestFiles: comments.TestFilesKeep}.Unset())
	assert.False(t, comments.Policy{Exported: comments.ExportedGodoc}.Unset())
	assert.False(t, comments.Policy{Unexported: comments.UnexportedDelete}.Unset())
	assert.False(t, comments.Policy{TestFiles: comments.TestFilesNone}.Unset())
}

func TestPolicy_DeletesAll(t *testing.T) {
	assert.True(t, comments.Policy{Exported: comments.ExportedNone}.DeletesAll())
	assert.False(t, comments.Policy{Exported: comments.ExportedGodoc}.DeletesAll())
}

func TestPolicy_OneLine(t *testing.T) {
	assert.True(t, comments.Policy{Exported: comments.ExportedGodoc}.OneLine())
	assert.False(t, comments.Policy{Exported: comments.ExportedNone}.OneLine())
}

func TestPolicy_Includes(t *testing.T) {
	test := &model.Declaration{Kind: model.FuncKind, Name: "TestThing", File: "thing_test.go"}
	helper := &model.Declaration{Kind: model.FuncKind, Name: "Helper", File: "thing_test.go"}
	plain := &model.Declaration{Kind: model.FuncKind, Name: "Thing", File: "thing.go"}

	assert.True(t, comments.Policy{}.Includes(plain))
	assert.False(t, comments.Policy{}.Includes(test))
	assert.False(t, comments.Policy{Tests: true}.Includes(helper))
	assert.True(t, comments.Policy{Tests: true}.Includes(test))
}

func TestIsTestFunction(t *testing.T) {
	for _, name := range []string{"TestThing", "BenchmarkThing", "FuzzThing", "ExampleThing"} {
		assert.True(t, comments.IsTestFunction(&model.Declaration{Kind: model.FuncKind, Name: name}), name)
	}
	assert.False(t, comments.IsTestFunction(&model.Declaration{Kind: model.FuncKind, Name: "Helper"}))
	assert.False(t, comments.IsTestFunction(&model.Declaration{Kind: model.TypeKind, Name: "TestThing"}))
}
