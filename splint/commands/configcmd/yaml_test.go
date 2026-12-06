package configcmd_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/commands/configcmd"
)

func TestChange(t *testing.T) {
	change := configcmd.Change{Path: []string{"comments", "exported"}, Value: "none"}
	assert.Equal(t, []string{"comments", "exported"}, change.Path)
	assert.Equal(t, "none", change.Value)
}

func TestPatch(t *testing.T) {
	raw := []byte(`# Keep this comment.
imports:
  company: # ours
    - github.com/titpetric/
unknown: keep
`)

	out, err := configcmd.Patch(raw, []configcmd.Change{
		{Path: []string{"comments", "exported"}, Value: "none"},
		{Path: []string{"comments", "unexported"}, Value: "delete"},
		{Path: []string{"imports", "project"}, Value: "example.com/app"},
		{Path: []string{"pairing", "allow"}, Value: []string{"bindings"}},
	})
	require.NoError(t, err)

	text := string(out)
	assert.Contains(t, text, "# Keep this comment.")
	assert.Contains(t, text, "unknown: keep")
	assert.Contains(t, text, "company: # ours")
	assert.Contains(t, text, "exported: none")
	assert.Contains(t, text, "unexported: delete")
	assert.Contains(t, text, "project: example.com/app")
	assert.Contains(t, text, "- bindings")

	assert.Less(t, strings.Index(text, "imports:"), strings.Index(text, "unknown:"))
	assert.Less(t, strings.Index(text, "unknown:"), strings.Index(text, "comments:"))
}

func TestPatchKeepsACommentOnTheChangedKey(t *testing.T) {
	raw := []byte("imports:\n  project: old # ours\n")

	out, err := configcmd.Patch(raw, []configcmd.Change{
		{Path: []string{"imports", "project"}, Value: "new"},
	})
	require.NoError(t, err)
	assert.Contains(t, string(out), "project: new")
	assert.Contains(t, string(out), "# ours")
}

func TestPatchNewFile(t *testing.T) {
	out, err := configcmd.Patch(nil, []configcmd.Change{
		{Path: []string{"comments", "exported"}, Value: "godoc"},
	})
	require.NoError(t, err)
	assert.Contains(t, string(out), "written by")
	assert.Contains(t, string(out), "exported: godoc")
}

func TestPatchMalformed(t *testing.T) {
	_, err := configcmd.Patch([]byte("comments: [not a mapping\n"), nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse .splint.yml")
}

func TestPatchCRLF(t *testing.T) {
	raw := []byte("imports:\r\n  project: old\r\n")
	out, err := configcmd.Patch(raw, []configcmd.Change{
		{Path: []string{"imports", "project"}, Value: "new"},
	})
	require.NoError(t, err)

	text := string(out)
	assert.Contains(t, text, "project: new")
	assert.Contains(t, text, "\r\n")
	assert.NotContains(t, strings.ReplaceAll(text, "\r\n", ""), "\n")
}
