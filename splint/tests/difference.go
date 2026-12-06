package tests

import (
	"fmt"
)

type Difference struct {
	Path string

	Left  string
	Right string
}

func (d Difference) String() string {
	return fmt.Sprintf("%s: %s != %s", d.Path, clip(d.Left), clip(d.Right))
}
