package filescope

import (
	"github.com/titpetric/tools/splint/model"
)

type Index struct {
	where map[string]string

	contained map[string]bool

	defs []*model.Definition
}

func New(defs []*model.Definition) *Index {
	index := &Index{
		where:     map[string]string{},
		contained: map[string]bool{},
		defs:      defs,
	}

	for _, def := range defs {
		for _, decl := range def.DeclarationList() {
			if decl.Receiver != "" {
				continue
			}
			for _, name := range decl.GetNames() {
				if name == "" || name == "_" {
					continue
				}
				index.where[name] = decl.File
			}
		}
	}

	return index
}

func (i *Index) Coupled(decl *model.Declaration) bool {
	if receiver := model.TypeRef(decl.Receiver); receiver != "" {
		if file, known := i.where[receiver]; known && file != decl.File {
			return true
		}
	}

	for name := range decl.Globals {
		if file, known := i.where[name]; known && file != decl.File {
			return true
		}
	}

	return false
}

func (i *Index) SelfContained(file string) bool {
	if answer, known := i.contained[file]; known {
		return answer
	}

	answer := true
	for _, def := range i.defs {
		for _, decl := range def.DeclarationList() {
			if decl.File != file {
				continue
			}
			if i.Coupled(decl) {
				answer = false
			}
		}
	}

	i.contained[file] = answer
	return answer
}
