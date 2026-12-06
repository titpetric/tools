package pairing

type Metric struct {
	Files int `json:"Files" yaml:"Files"`
	Tests int `json:"Tests" yaml:"Tests"`

	Paired int `json:"Paired" yaml:"Paired"`

	StandaloneFiles int `json:"StandaloneFiles" yaml:"StandaloneFiles"`
	StandaloneTests int `json:"StandaloneTests" yaml:"StandaloneTests"`

	TestedElsewhere int
}
