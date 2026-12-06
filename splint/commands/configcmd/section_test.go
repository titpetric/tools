package configcmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	settings "github.com/titpetric/tools/splint/config"
)

func TestSections(t *testing.T) {
	groups := sections()
	require.Len(t, groups, 8)

	seen := map[string]bool{}
	for _, group := range groups {
		for _, f := range group.fields {
			assert.False(t, seen[f.key], f.key)
			seen[f.key] = true
		}
	}
	assert.Len(t, seen, 23)
}

func TestSectionsApply(t *testing.T) {
	cfg := settings.Default()
	for _, group := range sections() {
		for _, f := range group.fields {
			require.NoError(t, f.apply(cfg, f.state(cfg)), f.key)
		}
	}
	assert.Equal(t, "godoc", cfg.Comments.Exported)
	assert.Equal(t, "keep", cfg.Comments.Unexported)
}
