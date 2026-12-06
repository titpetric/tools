package configcmd_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/commands/configcmd"
)

func TestRun(t *testing.T) {
	var out bytes.Buffer
	err := configcmd.Run(context.Background(), t.TempDir(), &out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "needs a terminal")
	assert.Contains(t, err.Error(), ".splint.yml")
}

func TestRunMalformed(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".splint.yml"), []byte("comments: [bad\n"), 0o644))

	var out bytes.Buffer
	err := configcmd.Run(context.Background(), dir, &out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), ".splint.yml")
}
