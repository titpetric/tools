package selfcontained

type Metric struct {
	Symbols int `json:"Symbols" yaml:"Symbols"`
	Coupled int `json:"Coupled" yaml:"Coupled"`

	Types     int `json:"Types" yaml:"Types"`
	TypesSelf int `json:"TypesSelf" yaml:"TypesSelf"`
	Funcs     int `json:"Funcs" yaml:"Funcs"`
	FuncsSelf int `json:"FuncsSelf" yaml:"FuncsSelf"`

	Test bool `json:"Test,omitempty" yaml:"Test,omitempty"`
}

func (m Metric) Coupling() float64 {
	if m.Symbols == 0 {
		return 0
	}
	return float64(m.Coupled) / float64(m.Symbols) * 100
}

func (m *Metric) add(in Metric) {
	m.Symbols += in.Symbols
	m.Coupled += in.Coupled
	m.Types += in.Types
	m.TypesSelf += in.TypesSelf
	m.Funcs += in.Funcs
	m.FuncsSelf += in.FuncsSelf
}
