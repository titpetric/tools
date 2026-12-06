package integration

type Metric struct {
	Tests    int `json:"Tests" yaml:"Tests"`
	Crossing int `json:"Crossing" yaml:"Crossing"`

	Integration int `json:"Integration" yaml:"Integration"`
}
