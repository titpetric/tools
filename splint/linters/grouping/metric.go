package grouping

type Metric struct {
	Symbols int `json:"Symbols" yaml:"Symbols"`

	Passing    int `json:"Passing" yaml:"Passing"`
	Violations int `json:"Violations" yaml:"Violations"`

	SelfContained int `json:"SelfContained,omitempty" yaml:"SelfContained,omitempty"`
}
