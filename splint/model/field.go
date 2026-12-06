package model

type Field struct {
	Name string `json:"Name" yaml:"Name"`

	Type string `json:"Type,omitempty" yaml:"Type,omitempty"`

	Path string `json:"Path" yaml:"Path"`

	Doc string `json:"Doc,omitempty" yaml:"Doc,omitempty"`

	Comment string `json:"Comment,omitempty" yaml:"Comment,omitempty"`

	Tag string `json:"Tag,omitempty" yaml:"Tag,omitempty"`

	JSONName string `json:"JSONName" yaml:"JSONName"`

	MapKey string `json:"MapKey,omitempty" yaml:"MapKey,omitempty"`
}

func (f *Field) TypeRef() string {
	return TypeRef(f.Type)
}
