package analyzer

import (
	"github.com/titpetric/tools/splint/gomod"
	"github.com/titpetric/tools/splint/model"
)

func FindModule(dir string) (*model.Module, error) {
	return gomod.Find(dir)
}
