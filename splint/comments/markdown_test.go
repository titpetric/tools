package comments_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/titpetric/tools/splint/comments"
)

func TestCanonicalMarkdown(t *testing.T) {
	for _, doc := range []string{
		"Name does a thing.\n\n- a list\n- another",
		"Name does a thing.\n\n\tcode := example",
		"Name does a thing.\n\n```go\n* not a list\n```",
		"Name does a thing.\n\n```go\ntrailing space \n\n\nblank lines\n```",
		"Name does a thing.\n\n   ```go\n   * not a list\n   ```",
		"Name does a thing.\n\n    ```go\n    * not a list\n    ```",
	} {
		assert.Empty(t, comments.CanonicalMarkdown(doc), doc)
	}

	for _, doc := range []string{
		"Name does a thing. \n",
		"* item",
		"1) item",
		"[ref]: https://example.com",
		"[text] (https://example.com)",
		"use ` code ` here",
		"a `lone backtick",
		"#heading",
		"####### deep",
		"# One\n\n### Three",
		"one\n\n\ntwo",
	} {
		assert.NotEmpty(t, comments.CanonicalMarkdown(doc), doc)
	}
}
