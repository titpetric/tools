package model

type Module struct {
	Path string `json:"Path" yaml:"Path"`

	GoVersion string `json:"GoVersion,omitempty" yaml:"GoVersion,omitempty"`

	Toolchain string `json:"Toolchain,omitempty" yaml:"Toolchain,omitempty"`

	Requires []Require `json:"Requires,omitempty" yaml:"Requires,omitempty"`

	Replaces []Replace `json:"Replaces,omitempty" yaml:"Replaces,omitempty"`

	Sums []Sum `json:"Sums,omitempty" yaml:"Sums,omitempty"`
}
