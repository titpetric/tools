package model

type Require struct {
	Path    string `json:"Path" yaml:"Path"`
	Version string `json:"Version" yaml:"Version"`

	Indirect bool `json:"Indirect,omitempty" yaml:"Indirect,omitempty"`
}
