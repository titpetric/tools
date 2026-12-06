package modcheck

type Dependency struct {
	Path    string `json:"Path" yaml:"Path"`
	Version string `json:"Version" yaml:"Version"`

	Files    int `json:"Files" yaml:"Files"`
	Packages int `json:"Packages" yaml:"Packages"`
	Symbols  int `json:"Symbols" yaml:"Symbols"`

	Reach  int   `json:"Reach,omitempty" yaml:"Reach,omitempty"`
	Weight int64 `json:"Weight,omitempty" yaml:"Weight,omitempty"`

	Indirect bool `json:"Indirect,omitempty" yaml:"Indirect,omitempty"`

	Replaced string `json:"Replaced,omitempty" yaml:"Replaced,omitempty"`

	Size   int64  `json:"Size,omitempty" yaml:"Size,omitempty"`
	Latest string `json:"Latest,omitempty" yaml:"Latest,omitempty"`

	packages map[string]bool
	symbols  map[string]bool

	requires []string

	testOnly bool

	blank bool
}

func (d Dependency) Kind() string {
	switch {
	case d.Replaced != "":
		return "replaced"
	case d.Indirect:
		return "indirect"
	case d.Files == 0:
		return "unused"
	case d.testOnly:
		return "test only"
	}
	return "direct"
}

func (d Dependency) Shipped() bool {
	return !d.Indirect && !d.testOnly && d.Files > 0
}
