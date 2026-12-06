package configcmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	settings "github.com/titpetric/tools/splint/config"
)

func TestEntries(t *testing.T) {
	assert.Equal(t, []string{"a", "b"}, entries(" a, , b "))
}

func TestValueEqual(t *testing.T) {
	assert.True(t, value{flag: true}.equal(value{flag: true}, kindBool))
	assert.True(t, value{text: "a, b"}.equal(value{text: "a,b"}, kindList))
	assert.True(t, value{text: " x "}.equal(value{text: "x"}, kindString))
	assert.False(t, value{text: "x"}.equal(value{text: "y"}, kindString))
}

func TestParseMap(t *testing.T) {
	got, err := parseMap("yaml=github.com/goccy/go-yaml, clone=github.com/huandu/go-clone")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"yaml":  "github.com/goccy/go-yaml",
		"clone": "github.com/huandu/go-clone",
	}, got)

	_, err = parseMap("broken")
	require.Error(t, err)
}

func TestParseAllowances(t *testing.T) {
	got, err := parseAllowances("parser/*.go=1500, main.go=0")
	require.NoError(t, err)
	assert.Equal(t, []settings.FileAllowance{
		{Path: "parser/*.go", MaxLines: 1500},
		{Path: "main.go", MaxLines: 0},
	}, got)

	_, err = parseAllowances("parser/*.go")
	require.Error(t, err)
}

func TestParseDeny(t *testing.T) {
	got, err := parseDeny("github.com/pkg/errors=errors, golang.org/x")
	require.NoError(t, err)
	assert.Equal(t, []settings.DenyEntry{
		{Prefix: "github.com/pkg/errors", Replacement: "errors"},
		{Prefix: "golang.org/x"},
	}, got)

	got, err = parseDeny("")
	require.NoError(t, err)
	assert.Empty(t, got)
}
