package model

type ProseFile struct {
	Path string `json:"Path" yaml:"Path"`

	Blocks []ProseBlock `json:"Blocks,omitempty" yaml:"Blocks,omitempty"`
}

type ProseBlock struct {
	Line int `json:"Line" yaml:"Line"`

	Text string `json:"Text" yaml:"Text"`

	Comment bool `json:"Comment,omitempty" yaml:"Comment,omitempty"`

	Depth int `json:"Depth,omitempty" yaml:"Depth,omitempty"`
}

func (d *DocumentRoot) AddProse(file *ProseFile) {
	if file == nil || len(file.Blocks) == 0 {
		return
	}
	d.Prose = append(d.Prose, file)
}
