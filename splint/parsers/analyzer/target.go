package analyzer

import (
	"golang.org/x/tools/go/packages"

	"github.com/titpetric/tools/splint/model"
)

type Target struct {
	Package *model.Package

	Syntax *packages.Package
}

type TargetList []*Target

func (t TargetList) Packages() []*model.Package {
	result := make([]*model.Package, 0, len(t))
	for _, target := range t {
		result = append(result, target.Package)
	}
	return result
}
