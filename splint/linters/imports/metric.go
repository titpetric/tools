package imports

type Metric struct {
	Files int `json:"Files" yaml:"Files"`
	Names int `json:"Names" yaml:"Names"`

	Collisions int `json:"Collisions" yaml:"Collisions"`

	Considered int `json:"Considered" yaml:"Considered"`
	Formatted  int `json:"Formatted" yaml:"Formatted"`

	Unused     int `json:"Unused" yaml:"Unused"`
	Unresolved int `json:"Unresolved" yaml:"Unresolved"`

	Moved int `json:"Moved" yaml:"Moved"`
}
