package gomod

import (
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

type Catalogue struct {
	modules map[string]*model.Module

	requires map[string]model.Require

	replaces map[string]model.Replace

	paths []string
}

func NewCatalogue(doc *model.DocumentRoot) *Catalogue {
	c := &Catalogue{
		modules:  map[string]*model.Module{},
		requires: map[string]model.Require{},
		replaces: map[string]model.Replace{},
	}
	if doc == nil {
		return c
	}

	for _, module := range doc.Modules {
		if module == nil {
			continue
		}
		c.modules[module.Path] = module

		for _, require := range module.Requires {
			if known, seen := c.requires[require.Path]; !seen || (known.Indirect && !require.Indirect) {
				c.requires[require.Path] = require
			}
		}
		for _, replace := range module.Replaces {
			c.replaces[replace.Path] = replace
		}
	}

	for path := range c.requires {
		c.paths = append(c.paths, path)
	}
	sort.Slice(c.paths, func(i, j int) bool {
		if len(c.paths[i]) != len(c.paths[j]) {
			return len(c.paths[i]) > len(c.paths[j])
		}
		return c.paths[i] < c.paths[j]
	})

	return c
}

func (c *Catalogue) Owner(importPath string) (model.Require, bool) {
	for _, path := range c.paths {
		if importPath == path || strings.HasPrefix(importPath, path+"/") {
			return c.requires[path], true
		}
	}
	return model.Require{}, false
}

func (c *Catalogue) Requires() []model.Require {
	out := make([]model.Require, 0, len(c.requires))
	for _, path := range c.paths {
		out = append(out, c.requires[path])
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func (c *Catalogue) Sums() []model.Sum {
	var out []model.Sum
	at := map[string]int{}

	for _, module := range c.Modules() {
		for _, sum := range module.Sums {
			key := sum.Path + "@" + sum.Version
			if index, seen := at[key]; seen {
				out[index].Zip = out[index].Zip || sum.Zip
				continue
			}
			at[key] = len(out)
			out = append(out, sum)
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Version < out[j].Version
	})

	return out
}

func (c *Catalogue) Replaces() []model.Replace {
	out := make([]model.Replace, 0, len(c.replaces))
	for _, replace := range c.replaces {
		out = append(out, replace)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func (c *Catalogue) Replaced(path string) (model.Replace, bool) {
	replace, ok := c.replaces[path]
	return replace, ok
}

func (c *Catalogue) Modules() []*model.Module {
	out := make([]*model.Module, 0, len(c.modules))
	for _, module := range c.modules {
		out = append(out, module)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func (c *Catalogue) Owns(importPath string) bool {
	for path := range c.modules {
		if importPath == path || strings.HasPrefix(importPath, path+"/") {
			return true
		}
	}
	return false
}

func Base(path string) string {
	at := strings.LastIndex(path, "/")
	if at < 0 {
		return path
	}

	suffix := path[at+1:]
	if len(suffix) < 2 || suffix[0] != 'v' {
		return path
	}
	for _, r := range suffix[1:] {
		if r < '0' || r > '9' {
			return path
		}
	}

	return path[:at]
}
