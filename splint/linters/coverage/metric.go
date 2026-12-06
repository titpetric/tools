package coverage

type Metric struct {
	Exported int `json:"Exported" yaml:"Exported"`
	Covered  int `json:"Covered" yaml:"Covered"`

	Constructors int `json:"Constructors" yaml:"Constructors"`

	Uncovered int `json:"Uncovered" yaml:"Uncovered"`
}
