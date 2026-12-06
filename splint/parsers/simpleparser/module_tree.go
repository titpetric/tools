package simpleparser

import (
	"path/filepath"

	"github.com/titpetric/tools/splint/gomod"
	"github.com/titpetric/tools/splint/model"
)

type moduleTree struct {
	root string

	found map[string]*model.Module

	dirs map[string]string
}

func newModuleTree(root string) *moduleTree {
	return &moduleTree{root: root, found: map[string]*model.Module{}, dirs: map[string]string{}}
}

func (t *moduleTree) of(dir string) *model.Module {
	if module, ok := t.found[dir]; ok {
		return module
	}

	module, moduleDir := t.read(dir)
	t.found[dir] = module
	t.dirs[dir] = moduleDir
	return module
}

func (t *moduleTree) dirOf(dir string) string {
	t.of(dir)
	return t.dirs[dir]
}

func (t *moduleTree) read(dir string) (*model.Module, string) {
	for {
		if module, err := gomod.Read(filepath.Join(dir, "go.mod")); err == nil {
			return module, dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, ""
		}
		dir = parent
	}
}
