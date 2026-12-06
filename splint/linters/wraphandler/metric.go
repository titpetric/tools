package wraphandler

type Metric struct {
	Handlers int `json:"Handlers" yaml:"Handlers"`
	Wrapped  int `json:"Wrapped" yaml:"Wrapped"`
}
