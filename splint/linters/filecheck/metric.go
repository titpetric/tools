package filecheck

type Metric struct {
	Lines int `json:"Lines" yaml:"Lines"`
	Size  int `json:"Size" yaml:"Size"`

	Test bool `json:"Test,omitempty" yaml:"Test,omitempty"`

	Long bool `json:"Long,omitempty" yaml:"Long,omitempty"`
}
