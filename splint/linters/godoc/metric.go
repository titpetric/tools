package godoc

type Metric struct {
	Exported   int `json:"Exported" yaml:"Exported"`
	Documented int `json:"Documented" yaml:"Documented"`

	Missing   int `json:"Missing" yaml:"Missing"`
	Format    int `json:"Format" yaml:"Format"`
	Verbose   int `json:"Verbose" yaml:"Verbose"`
	Outweighs int `json:"Outweighs" yaml:"Outweighs"`
	Restates  int `json:"Restates" yaml:"Restates"`
	None      int `json:"None" yaml:"None"`
	Markdown  int `json:"Markdown" yaml:"Markdown"`
	Internals int `json:"Internals" yaml:"Internals"`
}
