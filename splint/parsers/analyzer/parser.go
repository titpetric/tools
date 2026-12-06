package analyzer

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/parsers/testfacts"
	"github.com/titpetric/tools/splint/pkg/splint"
)

const ParserName = "astparser"

type Parser struct {
	options splint.Options

	tagged model.DefinitionList
}

func New(options splint.Options) *Parser {
	return &Parser{options: options}
}

func (p *Parser) Parse(ctx context.Context) (*model.DocumentRoot, error) {
	root, err := filepath.Abs(p.options.SourcePath)
	if err != nil {
		return nil, err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Chdir(cwd) }()

	doc := model.NewDocumentRoot(root, ParserName)

	defs, err := p.definitions(ctx, doc, root)
	if err != nil {
		return nil, err
	}

	doc.Packages = model.DefinitionList(defs)
	doc.Tagged = p.tagged
	p.tagged = nil
	for _, def := range doc.Tagged {
		testfacts.Fill(def)
		if !p.options.IncludeSources {
			def.ClearSource()
		}
	}
	doc.Sort()
	return doc, nil
}

func (p *Parser) definitions(ctx context.Context, doc *model.DocumentRoot, root string) ([]*model.Definition, error) {
	var defs []*model.Definition

	if p.options.Recursive() {
		modules, err := ListModules(p.options.SourcePath, p.options.Pattern)
		if err != nil {
			return nil, err
		}
		defs, err = p.walkModules(ctx, doc, root, modules)
		if err != nil {
			return nil, err
		}
	} else {
		module, err := FindModule(p.options.SourcePath)
		if err != nil {
			return nil, err
		}

		d, err := p.walkPackage(ctx, p.options.SourcePath)
		if err != nil {
			return nil, err
		}
		setModule(d, module)
		doc.AddModule(module)
		defs = d
	}

	defs = unique(defs)
	p.trim(defs)
	return defs, nil
}

func (p *Parser) walkModules(ctx context.Context, doc *model.DocumentRoot, root string, modules []Module) ([]*model.Definition, error) {
	var result []*model.Definition

	for _, m := range modules {
		from := len(p.tagged)
		defs, err := p.walkPackage(ctx, m.Dir)
		if err != nil {
			return nil, err
		}

		if module, err := ReadModule(m.Filename); err == nil {
			setModule(defs, module)
			doc.AddModule(module)
		}

		if rel := strings.TrimPrefix(strings.TrimPrefix(m.Dir, root), string(filepath.Separator)); rel != "" {
			for _, def := range append(defs, p.tagged[from:]...) {
				def.Package.Path = "." + filepath.Join(rel, strings.TrimPrefix(def.Package.Path, "."))
			}
		}

		result = append(result, defs...)
	}
	return result, nil
}

func (p *Parser) walkPackage(ctx context.Context, sourcePath string) ([]*model.Definition, error) {
	defer runtime.GC()

	targets, err := ListPackages(sourcePath, p.options.Pattern)
	if err != nil {
		return nil, err
	}

	defs := []*model.Definition{}
	for _, target := range targets {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		pkg := target.Package
		if pkg.TestPackage && !p.options.IncludeTests {
			continue
		}

		d, err := Load(target, p.options)
		if err != nil {
			return nil, err
		}

		if pkg.TestPackage && !strings.HasSuffix(pkg.Package, "_test") {
			pkg.Package += "_test"
			pkg.ImportPath += "_test"
		}

		for _, def := range d {
			def.Package.ID = pkg.ID
			def.Package.ImportPath = pkg.ImportPath
			def.Package.Path = pkg.Path
			def.Package.Package = pkg.Package
			def.Package.TestPackage = pkg.TestPackage
		}

		defs = append(defs, d...)
		runtime.GC()
	}

	if p.options.IncludeTestFacts && p.options.IncludeTests {
		p.tagged = append(p.tagged, p.loadTagged(defs)...)
	}
	return defs, nil
}

func (p *Parser) trim(defs []*model.Definition) {
	for _, def := range defs {
		if p.options.IncludeTestFacts && p.options.IncludeTests {
			testfacts.Fill(def)
		}
		if !p.options.IncludeSources {
			def.ClearSource()
		}
		if !p.options.IncludeTestFacts {
			for _, decl := range def.Funcs {
				decl.Calls = nil
			}
		}
		if !def.TestPackage || !p.options.IncludeTests {
			def.ClearTestFiles()
		}
		if def.TestPackage {
			def.ClearNonTestFiles()
			if !strings.HasSuffix(def.DocFile, "_test.go") {
				def.Doc, def.DocLine, def.DocFile = "", 0, ""
			}
		}
	}
}

func setModule(defs []*model.Definition, module *model.Module) {
	if module == nil {
		return
	}
	for _, def := range defs {
		def.Module = module
	}
}

func unique(defs []*model.Definition) []*model.Definition {
	result := make([]*model.Definition, 0, len(defs))

	for _, def := range defs {
		var match bool
		for _, res := range result {
			if res.ID == def.ID {
				match = true
				res.Merge(def)
				break
			}
		}
		if !match {
			result = append(result, def)
		}
	}

	return result
}
