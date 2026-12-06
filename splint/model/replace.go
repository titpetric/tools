package model

type Replace struct {
	Path    string `json:"Path" yaml:"Path"`
	Version string `json:"Version,omitempty" yaml:"Version,omitempty"`

	NewPath    string `json:"NewPath" yaml:"NewPath"`
	NewVersion string `json:"NewVersion,omitempty" yaml:"NewVersion,omitempty"`
}
