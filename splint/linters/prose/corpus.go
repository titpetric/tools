package prose

import (
	"strings"

	"github.com/titpetric/tools/splint/model"
)

type Block struct {
	File string
	Line int
	Text string

	Prose bool
}

type Corpus struct {
	Blocks []Block
}

func (c *Corpus) Docs() *Corpus {
	out := &Corpus{}
	for _, block := range c.Blocks {
		if !block.Prose {
			out.Blocks = append(out.Blocks, block)
		}
	}
	return out
}

func FromDocument(root *model.DocumentRoot) *Corpus {
	corpus := &Corpus{}

	for _, def := range root.Packages {
		if !def.TestPackage {
			corpus.add(def.Path, 0, def.Doc, false)
		}
		for _, decl := range def.DeclarationList() {
			corpus.add(decl.File, decl.Line, decl.Doc, false)
		}
	}

	for _, file := range root.Prose {
		for _, block := range file.Blocks {
			corpus.add(file.Path, block.Line, block.Text, true)
		}
	}

	return corpus
}

func (c *Corpus) add(file string, line int, doc string, prose bool) {
	if strings.TrimSpace(doc) == "" {
		return
	}

	var kept []string
	for _, one := range strings.Split(doc, "\n") {
		if strings.HasPrefix(one, "\t") || strings.HasPrefix(one, "    ") {
			continue
		}
		if trimmed := strings.TrimSpace(one); trimmed != "" {
			kept = append(kept, trimmed)
		}
	}

	if text := strings.Join(kept, " "); text != "" {
		c.Blocks = append(c.Blocks, Block{File: file, Line: line, Text: text, Prose: prose})
	}
}
