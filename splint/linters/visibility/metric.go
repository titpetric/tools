package visibility

type Metric struct {
	ExportedTypes int `json:"ExportedTypes" yaml:"ExportedTypes"`
	InternalTypes int `json:"InternalTypes" yaml:"InternalTypes"`

	ExportedFuncs int `json:"ExportedFuncs" yaml:"ExportedFuncs"`
	InternalFuncs int `json:"InternalFuncs" yaml:"InternalFuncs"`

	InternalLines int `json:"InternalLines" yaml:"InternalLines"`
	Lines         int `json:"Lines" yaml:"Lines"`
}

func (m Metric) Exported() int {
	return m.ExportedTypes + m.ExportedFuncs
}

func (m Metric) Internal() int {
	return m.InternalTypes + m.InternalFuncs
}

func (m Metric) Ratio() float64 {
	if m.Lines == 0 {
		return 0
	}
	return float64(m.InternalLines) / float64(m.Lines) * 100
}
