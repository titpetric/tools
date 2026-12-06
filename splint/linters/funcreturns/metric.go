package funcreturns

type Metric struct {
	Funcs      int `json:"Funcs" yaml:"Funcs"`
	Considered int `json:"Considered" yaml:"Considered"`
	Passing    int `json:"Passing" yaml:"Passing"`
}
