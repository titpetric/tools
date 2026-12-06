package config_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/config"
)

func TestAddFixedCreatesTheFile(t *testing.T) {
	userConfig(t)

	require.NoError(t, config.AddFixed(3))

	stats, err := config.LoadStats()
	require.NoError(t, err)
	assert.Equal(t, 3, stats.Imports.Fixed)
}

func TestAddFixedAccumulates(t *testing.T) {
	userConfig(t)

	require.NoError(t, config.AddFixed(3))
	require.NoError(t, config.AddFixed(4))
	require.NoError(t, config.AddFixed(0))

	stats, err := config.LoadStats()
	require.NoError(t, err)
	assert.Equal(t, 7, stats.Imports.Fixed)
}

func TestAddFixedKeepsComments(t *testing.T) {
	userConfig(t)

	path, err := config.StatsPath()
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte(`# What splint has counted on this machine.
imports:
  # Files whose import block was rewritten.
  fixed: 5
`), 0o644))

	require.NoError(t, config.AddFixed(1))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "# What splint has counted on this machine.")
	assert.Contains(t, string(data), "# Files whose import block was rewritten.")

	stats, err := config.LoadStats()
	require.NoError(t, err)
	assert.Equal(t, 6, stats.Imports.Fixed)
}

func TestAddFixedIsNotWrittenBesideTheTree(t *testing.T) {
	userConfig(t)

	tree := t.TempDir()
	require.NoError(t, config.AddFixed(2))

	entries, err := os.ReadDir(tree)
	require.NoError(t, err)
	assert.Empty(t, entries, "the counter was written into the tree")
}

func TestLoadStatsWithoutAFile(t *testing.T) {
	userConfig(t)

	stats, err := config.LoadStats()
	require.NoError(t, err)
	assert.Equal(t, 0, stats.Imports.Fixed)
}

func userConfig(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	return dir
}
