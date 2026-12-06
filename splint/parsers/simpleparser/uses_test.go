package simpleparser

import (
	"reflect"
	"testing"
)

func TestUses(t *testing.T) {
	src := newSource("x.go", []byte(`package p

func f(w io.Writer) {
	fmt.Fprintln(w, os.Args)
}
`))

	want := []string{"fmt", "io", "os"}
	if got := uses(src); !reflect.DeepEqual(got, want) {
		t.Errorf("uses() = %#v, want %#v", got, want)
	}
}

func TestUsesReadsAVariadicParameterType(t *testing.T) {
	src := newSource("x.go", []byte(`package p

func New(baseFS fs.FS, opts ...vuego.LoadOption) *Service {
	return nil
}
`))

	want := []string{"fs", "vuego"}
	if got := uses(src); !reflect.DeepEqual(got, want) {
		t.Errorf("uses() = %#v, want %#v", got, want)
	}
}

func TestUsesIgnoresASpreadArgument(t *testing.T) {
	src := newSource("x.go", []byte(`package p

func f(args []any) {
	fmt.Println(args...)
}
`))

	want := []string{"fmt"}
	if got := uses(src); !reflect.DeepEqual(got, want) {
		t.Errorf("uses() = %#v, want %#v", got, want)
	}
}
