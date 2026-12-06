package prose

type Metric struct {
	Blocks int `json:"Blocks" yaml:"Blocks"`
	Words  int `json:"Words" yaml:"Words"`

	BlockWords int `json:"BlockWords" yaml:"BlockWords"`

	SentenceWords int `json:"SentenceWords" yaml:"SentenceWords"`
	P90Words      int `json:"P90Words" yaml:"P90Words"`

	Subordinators float64 `json:"Subordinators" yaml:"Subordinators"`
	Stacked       float64 `json:"Stacked" yaml:"Stacked"`

	Shapes int `json:"Shapes" yaml:"Shapes"`
}
