package resolve_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/resolve"
)

func tree() *model.DocumentRoot {
	module := &model.Module{
		Path: "example.com/app",
		Requires: []model.Require{
			{Path: "github.com/stretchr/testify", Version: "v1.11.1"},
			{Path: "gopkg.in/yaml.v3", Version: "v3.0.1"},
		},
	}

	pkg := func(dir, name string, files ...model.File) *model.Definition {
		importPath := module.Path
		if dir != "." {
			importPath += "/" + dir
		}
		return &model.Definition{
			Package: model.Package{
				Package:    name,
				ImportPath: importPath,
				Path:       "./" + dir,
			},
			Module: module,
			Files:  files,
		}
	}

	imports := func(name string, paths ...string) model.File {
		decl := model.ImportDecl{Block: true}
		for _, one := range paths {
			decl.Specs = append(decl.Specs, model.ImportSpec{Path: one})
		}
		return model.File{Name: name, ImportDecls: model.ImportDeclList{decl}}
	}

	root := model.NewDocumentRoot(".", "test")
	root.AddModule(module)
	root.Packages = model.DefinitionList{
		pkg(".", "app"),
		pkg("model", "model"),
		pkg("service1", "service1"),
		pkg("service1/model", "model"),
		pkg("service2", "service2"),
		pkg("service2/model", "model"),
		pkg("service2/storage", "storage"),
		pkg("client", "client", imports("client.go", "github.com/stretchr/testify/assert", "net/http")),
	}

	return root
}

func find(root *model.DocumentRoot, dir string) *model.Definition {
	for _, def := range root.Packages {
		if def.Package.Path == "./"+dir {
			return def
		}
	}
	return nil
}

func TestLookupPrefersTheNearestPackage(t *testing.T) {
	root := tree()
	index := resolve.New(root, nil)

	tests := []struct {
		from   string
		name   string
		expect string
	}{
		{"service2/storage", "model", "example.com/app/service2/model"},
		{"service2", "model", "example.com/app/service2/model"},
		{"service1", "model", "example.com/app/service1/model"},
		{".", "model", "example.com/app/model"},
		{"client", "model", "example.com/app/model"},
	}

	for _, test := range tests {
		t.Run(test.from+" reaches "+test.name, func(t *testing.T) {
			result := index.Lookup(find(root, test.from), test.name)
			assert.Equal(t, test.expect, result.Path)
			assert.Equal(t, resolve.SourceLocal, result.Source)
		})
	}
}

func TestLookupLearnsFromTheTree(t *testing.T) {
	root := tree()
	index := resolve.New(root, nil)

	result := index.Lookup(find(root, "service2/storage"), "assert")
	assert.Equal(t, "github.com/stretchr/testify/assert", result.Path)
	assert.Equal(t, resolve.SourceTree, result.Source)

	result = index.Lookup(find(root, "service1"), "http")
	assert.Equal(t, "net/http", result.Path)
	assert.Equal(t, resolve.SourceTree, result.Source)
}

func TestLookupFallsBackToTheModuleRequirement(t *testing.T) {
	index := resolve.New(tree(), nil)

	result := index.Lookup(find(tree(), "service1"), "yaml")
	assert.Equal(t, "gopkg.in/yaml.v3", result.Path)
	assert.Equal(t, resolve.SourceModule, result.Source)
}

func TestLookupAliasWins(t *testing.T) {
	root := tree()
	index := resolve.New(root, map[string]string{"model": "example.com/other/model"})

	result := index.Lookup(find(root, "service2/storage"), "model")
	assert.Equal(t, "example.com/other/model", result.Path)
	assert.Equal(t, resolve.SourceAlias, result.Source)
}

func TestLookupReportsAmbiguity(t *testing.T) {
	root := tree()
	root.Packages[7].Files[0].ImportDecls[0].Specs = append(
		root.Packages[7].Files[0].ImportDecls[0].Specs,
		model.ImportSpec{Path: "example.com/other/assert"},
	)

	result := resolve.New(root, nil).Lookup(find(root, "service1"), "assert")
	assert.False(t, result.Found())
	assert.True(t, result.Ambiguous())
	assert.Equal(t, []string{"example.com/other/assert", "github.com/stretchr/testify/assert"}, result.Candidates)
}

func TestLookupFindsNothing(t *testing.T) {
	root := tree()

	result := resolve.New(root, nil).Lookup(find(root, "service1"), "nope")
	assert.False(t, result.Found())
	assert.False(t, result.Ambiguous())
	assert.Empty(t, result.Source)
}

func TestIndex_Name(t *testing.T) {
	index := resolve.New(tree(), nil)

	tests := []struct {
		path  string
		name  string
		known bool
	}{
		{"example.com/app/service1/model", "model", true},
		{"github.com/stretchr/testify/assert", "assert", true},
		{"github.com/goccy/go-yaml", "yaml", true},
		{"example.com/app/frontend", "frontend", false},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			name, known := index.Name(test.path)
			assert.Equal(t, test.name, name)
			assert.Equal(t, test.known, known)
		})
	}
}

func TestIndex_Moved(t *testing.T) {
	index := resolve.New(tree(), nil)

	tests := []struct {
		name   string
		path   string
		expect string
	}{
		{"a package the tree moved under service2", "example.com/app/storage", "example.com/app/service2/storage"},
		{"a package of the tree sits where the path says", "example.com/app/model", ""},
		{"the standard library moves nowhere", "net/http", ""},
		{"a requirement is not the tree's to move", "github.com/stretchr/testify/assert", ""},
		{"a name three packages answer to places nothing", "example.com/app/old/model", ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := index.Moved(model.ImportSpec{Path: test.path})
			assert.Equal(t, test.expect, result.Path)
			if test.expect != "" {
				assert.Equal(t, resolve.SourceMoved, result.Source)
			}
		})
	}

	assert.Equal(t, []string{"example.com/app/model", "example.com/app/service1/model", "example.com/app/service2/model"},
		index.Moved(model.ImportSpec{Path: "example.com/app/old/model"}).Candidates,
		"three packages answer to model and the result names all of them")
}

func TestMovedKeepsTheFileBuilding(t *testing.T) {
	root := tree()
	root.Packages = append(root.Packages, &model.Definition{
		Package: model.Package{Package: "cli", ImportPath: "example.com/app/tool", Path: "./tool"},
		Module:  root.Modules[0],
	})

	index := resolve.New(root, nil)

	assert.False(t, index.Moved(model.ImportSpec{Path: "example.com/app/x/tool"}).Found(),
		"the file writes tool and the package at that directory is called cli")
	assert.Equal(t, "example.com/app/tool",
		index.Moved(model.ImportSpec{Name: "cli", Path: "example.com/app/x/tool"}).Path,
		"an alias says what the file writes, and cli is what it writes")
}

func TestMovedReadsARenamedDirectory(t *testing.T) {
	root := tree()
	root.Packages = append(root.Packages, &model.Definition{
		Package: model.Package{Package: "cli", ImportPath: "example.com/app/tool", Path: "./tool"},
		Module:  root.Modules[0],
	})

	result := resolve.New(root, nil).Moved(model.ImportSpec{Path: "example.com/app/cli"})
	assert.Equal(t, "example.com/app/tool", result.Path)
	assert.Equal(t, resolve.SourceMoved, result.Source)
}

func TestMovedLeavesARequiredModuleAlone(t *testing.T) {
	root := tree()
	root.Modules[0].Requires = append(root.Modules[0].Requires, model.Require{Path: "example.com/app/tool", Version: "v1.0.0"})

	assert.False(t, resolve.New(root, nil).Moved(model.ImportSpec{Path: "example.com/app/tool/storage"}).Found())
}

func TestLookupStopsAtTheModule(t *testing.T) {
	root := tree()
	nested := &model.Module{Path: "example.com/app/service2/tool"}
	root.AddModule(nested)
	root.Packages = append(root.Packages, &model.Definition{
		Package: model.Package{Package: "helper", ImportPath: "example.com/app/service2/tool/helper", Path: "./service2/tool/helper"},
		Module:  nested,
	})

	index := resolve.New(root, nil)

	assert.False(t, index.Lookup(find(root, "service2/storage"), "helper").Found(),
		"a package of the outer module does not reach into the nested one")
	assert.False(t, index.Lookup(find(root, "service2/tool/helper"), "model").Found(),
		"and the nested module does not reach back out for model either")
}
