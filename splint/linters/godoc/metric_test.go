package godoc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/titpetric/tools/splint/linters/godoc"
)

func TestMetric(t *testing.T) {
	metric := godoc.Metric{Exported: 2, Documented: 1, Missing: 1, None: 3, Markdown: 4}
	assert.Equal(t, 2, metric.Exported)
	assert.Equal(t, 1, metric.Documented)
	assert.Equal(t, 1, metric.Missing)
	assert.Equal(t, 3, metric.None)
	assert.Equal(t, 4, metric.Markdown)
}
