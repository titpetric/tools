package analyzer

import (
	"github.com/titpetric/tools/splint/gomod"
	"github.com/titpetric/tools/splint/model"
)

func ReadModule(filename string) (*model.Module, error) {
	return gomod.Read(filename)
}
