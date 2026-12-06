package model

import (
	"fmt"
	"strings"
)

type Package struct {
	ID          string `json:"ID" yaml:"ID"`
	Package     string `json:"Package" yaml:"Package"`
	ImportPath  string `json:"ImportPath" yaml:"ImportPath"`
	Path        string `json:"Path" yaml:"Path"`
	TestPackage bool   `json:"TestPackage" yaml:"TestPackage"`

	Complexity *Complexity `json:"Complexity,omitempty" yaml:"Complexity,omitempty"`
}

func (p Package) Name() string {
	return p.Package
}

func (p Package) String() string {
	return fmt.Sprintf("package=%s import_path=%s path=%s test_package=%v", p.Package, p.ImportPath, p.Path, p.TestPackage)
}

func (p Package) Equal(in Package) bool {
	return p.ImportPath == in.ImportPath
}

func (p Package) Namespace(suffix string) string {
	var namespace string
	packagePath := strings.Trim(p.Path, "./")
	if packagePath != "" {
		namespace = strings.ReplaceAll(packagePath, "/", ".")
	}
	if namespace == "" {
		namespace = p.Package
	}
	return namespace + suffix
}
