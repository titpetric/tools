package model

type Statistics struct {
	Labels []string `json:"Labels" yaml:"Labels"`

	Rows [][]string `json:"Rows" yaml:"Rows"`

	Header string `json:"Header,omitempty" yaml:"Header,omitempty"`
	Footer string `json:"Footer,omitempty" yaml:"Footer,omitempty"`
}

type StatisticsOption func(*Statistics)

func HeaderText(text string) StatisticsOption {
	return func(s *Statistics) { s.Header = text }
}

func FooterText(text string) StatisticsOption {
	return func(s *Statistics) { s.Footer = text }
}

func NewStatistics(labels []string, rows [][]string, options ...StatisticsOption) Statistics {
	out := Statistics{Labels: labels, Rows: rows}
	for _, option := range options {
		option(&out)
	}
	return out
}

func (s Statistics) Empty() bool {
	return len(s.Rows) == 0
}
