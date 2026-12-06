package splint

type Options struct {
	SourcePath string

	Pattern string

	IncludeTests bool

	IncludeSources bool

	IncludeImports bool

	IncludeTestFacts bool

	IncludeProse bool

	Verbose bool
}

func NewOptions() Options {
	return Options{
		SourcePath: ".",
		Pattern:    ".",
	}
}

func (o Options) Recursive() bool {
	return o.Pattern == "./..."
}
