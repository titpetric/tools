package simpleparser

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/parsers/testfacts"
	"github.com/titpetric/tools/splint/pkg/splint"
)

const ParserName = "simpleparser"

type Parser struct {
	options splint.Options
}

func New(options splint.Options) *Parser {
	return &Parser{options: options}
}

func (p *Parser) Parse(ctx context.Context) (*model.DocumentRoot, error) {
	root, err := filepath.Abs(p.options.SourcePath)
	if err != nil {
		return nil, err
	}

	doc := model.NewDocumentRoot(root, ParserName)

	dirs, err := p.directories(root)
	if err != nil {
		return nil, err
	}

	modules := newModuleTree(root)
	for _, dir := range dirs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		module := modules.of(dir)
		modulePath := ""
		if module != nil {
			modulePath = module.Path
		}

		defs, err := p.readDir(root, modules.dirOf(dir), modulePath, dir)
		if err != nil {
			return nil, err
		}
		for _, def := range defs {
			if module != nil {
				def.Module = module
				doc.AddModule(module)
			}
			doc.Packages = append(doc.Packages, def)
		}
	}

	if len(doc.Modules) > 0 {
		packages := doc.Packages[:0]
		for _, def := range doc.Packages {
			if def.ImportPath == "" {
				continue
			}
			packages = append(packages, def)
		}
		doc.Packages = packages
	}

	if p.options.IncludeTestFacts && p.options.IncludeTests {
		if err := ReadTagged(doc, p.options); err != nil {
			return nil, err
		}
	}

	p.trim(doc.Packages)
	doc.Sort()
	return doc, nil
}

func (p *Parser) directories(root string) ([]string, error) {
	if !p.options.Recursive() {
		return []string{root}, nil
	}

	var dirs []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		if path != root && skipDir(entry.Name()) {
			return filepath.SkipDir
		}
		if hasGoFiles(path) {
			dirs = append(dirs, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(dirs)
	return dirs, nil
}

func hasGoFiles(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			return true
		}
	}
	return false
}

func (p *Parser) trim(defs model.DefinitionList) {
	for _, def := range defs {
		if p.options.IncludeTestFacts && p.options.IncludeTests {
			testfacts.Fill(def)
		}
		if !p.options.IncludeSources {
			def.ClearSource()
		}
		if !def.TestPackage || !p.options.IncludeTests {
			def.ClearTestFiles()
		}
		if def.TestPackage {
			def.ClearNonTestFiles()
		}
	}
}

func skipDir(name string) bool {
	switch name {
	case "vendor", "testdata", "node_modules":
		return true
	}
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}
