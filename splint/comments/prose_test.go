package comments_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/model"
)

func TestProseLines(t *testing.T) {
	doc := "Name does a thing.\n\n\tcode example\n    indented\nName returns a value."
	assert.Equal(t, []string{"Name does a thing.", "Name returns a value."}, comments.ProseLines(doc))
}

func TestDocBudget(t *testing.T) {
	body := &model.Declaration{File: "thing.go", Complexity: &model.Complexity{Lines: 5, Blocks: 2}}
	assert.Equal(t, 3, comments.DocBudget(body, false))
	assert.Equal(t, 1, comments.DocBudget(body, true))

	assert.Zero(t, comments.DocBudget(&model.Declaration{File: "thing.go"}, false))
	assert.Zero(t, comments.DocBudget(&model.Declaration{
		File:       "doc.go",
		Complexity: &model.Complexity{Lines: 5},
	}, false))
}

func TestOverBudget(t *testing.T) {
	decl := &model.Declaration{
		File:       "thing.go",
		Complexity: &model.Complexity{Lines: 5},
		Doc:        "Thing does a thing.\nIt also does another.",
	}
	assert.True(t, comments.OverBudget(decl))

	decl.Doc = "Thing does a thing."
	assert.False(t, comments.OverBudget(decl))

	assert.False(t, comments.OverBudget(&model.Declaration{
		File: "doc.go",
		Doc:  "one\ntwo",
	}))
}
