package model

type Complexity struct {
	Cognitive  int `json:"Cognitive" yaml:"Cognitive"`
	Cyclomatic int `json:"Cyclomatic" yaml:"Cyclomatic"`
	Lines      int `json:"Lines" yaml:"Lines"`

	Exits int `json:"Exits,omitempty" yaml:"Exits,omitempty"`

	Blocks int `json:"Blocks,omitempty" yaml:"Blocks,omitempty"`

	Coverage float64 `json:"Coverage,omitempty" yaml:"Coverage,omitempty"`
}
