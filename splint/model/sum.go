package model

type Sum struct {
	Path    string `json:"Path" yaml:"Path"`
	Version string `json:"Version" yaml:"Version"`

	Zip bool `json:"Zip,omitempty" yaml:"Zip,omitempty"`
}
