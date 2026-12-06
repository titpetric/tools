package model

const SchemaVersion = 1

type DocumentRoot struct {
	SchemaVersion int `json:"SchemaVersion" yaml:"SchemaVersion"`

	Root string `json:"Root" yaml:"Root"`

	Parser string `json:"Parser,omitempty" yaml:"Parser,omitempty"`

	Modules []*Module `json:"Modules,omitempty" yaml:"Modules,omitempty"`

	Packages DefinitionList `json:"Packages" yaml:"Packages"`

	Tagged DefinitionList `json:"Tagged,omitempty" yaml:"Tagged,omitempty"`

	Prose []*ProseFile `json:"Prose,omitempty" yaml:"Prose,omitempty"`
}

func NewDocumentRoot(root, parser string) *DocumentRoot {
	return &DocumentRoot{
		SchemaVersion: SchemaVersion,
		Root:          root,
		Parser:        parser,
		Packages:      DefinitionList{},
	}
}

func (d *DocumentRoot) AddModule(module *Module) {
	if module == nil {
		return
	}
	for _, known := range d.Modules {
		if known.Path == module.Path {
			return
		}
	}
	d.Modules = append(d.Modules, module)
}

func (d *DocumentRoot) Sort() {
	for _, def := range d.Packages {
		def.Sort()
	}
	d.Packages.Sort()
}
