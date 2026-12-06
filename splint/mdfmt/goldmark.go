package mdfmt

import (
	"github.com/Kunde21/markdownfmt/v3/markdown"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

var reader = goldmark.New(goldmark.WithExtensions(extension.GFM))

func renderer(opts Options) goldmark.Markdown {
	render := markdown.NewRenderer()

	settings := []markdown.Option{markdown.WithCodeFormatters(markdown.GoCodeFormatter)}
	if opts.SoftWraps {
		settings = append(settings, markdown.WithSoftWraps())
	}
	render.AddMarkdownOptions(settings...)

	return goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAttribute()),
		goldmark.WithRenderer(render),
	)
}

func parse(source []byte) ast.Node {
	return reader.Parser().Parse(text.NewReader(source))
}

func codeSpans(source []byte) []string {
	var found []string

	root := parse(source)
	ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		span, ok := node.(*ast.CodeSpan)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}
		found = append(found, string(span.Text(source)))
		return ast.WalkSkipChildren, nil
	})

	return found
}
