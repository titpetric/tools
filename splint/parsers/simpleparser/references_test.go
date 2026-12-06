package simpleparser

import (
	"reflect"
	"testing"
)

func TestSelectors(t *testing.T) {
	tests := []struct {
		line string
		want []selector
	}{
		{line: "http.Error(w, msg, http.StatusNotFound)", want: []selector{
			{pkg: "http", symbol: "Error"},
			{pkg: "http", symbol: "StatusNotFound"},
		}},
		{line: "a.B.C()", want: []selector{{pkg: "a", symbol: "B"}}},
		{line: "x := 1.5", want: nil},
		{line: "f().X", want: nil},
		{line: "no selector here", want: nil},
		{line: "func New(opts ...vuego.LoadOption) *Service {", want: []selector{
			{pkg: "vuego", symbol: "LoadOption"},
		}},
		{line: "func New(baseFS fs.FS, opts ...vuego.LoadOption) *Service {", want: []selector{
			{pkg: "fs", symbol: "FS"},
			{pkg: "vuego", symbol: "LoadOption"},
		}},
		{line: "f(args...)", want: nil},
		{line: "f(m.Items...)", want: []selector{{pkg: "m", symbol: "Items"}}},
	}

	for _, test := range tests {
		if got := selectors(test.line); !reflect.DeepEqual(got, test.want) {
			t.Errorf("selectors(%q) = %#v, want %#v", test.line, got, test.want)
		}
	}
}

func TestFileReferences(t *testing.T) {
	src := newSource("x.go", []byte(`package p

func f() {
	fmt.Println(os.Args)
	local.thing()
	fmt.unexported()
}
`))

	file := &file{aliases: map[string]bool{"fmt": true, "os": true}, names: map[string]bool{"local": true}}
	got := file.references(src, 3, 0, 6, nil)

	want := map[string][]string{"fmt": {"Println"}, "os": {"Args"}}
	if !reflect.DeepEqual(map[string][]string(got), want) {
		t.Errorf("references() = %#v, want %#v", got, want)
	}
}

func TestFileReferencesSkipsShadowedNames(t *testing.T) {
	src := newSource("x.go", []byte(`package p

func Run(config config.Config) {
	fmt.Println(config.Env)
}
`))

	file := &file{aliases: map[string]bool{"config": true, "fmt": true}, names: map[string]bool{}}
	got := file.references(src, 3, 0, 4, []string{"config"})

	want := map[string][]string{"fmt": {"Println"}}
	if !reflect.DeepEqual(map[string][]string(got), want) {
		t.Errorf("references() = %#v, want %#v", got, want)
	}
}

func TestExported(t *testing.T) {
	tests := map[string]bool{"Name": true, "name": false, "": false, "_x": false}

	for name, want := range tests {
		if got := exported(name); got != want {
			t.Errorf("exported(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestTrimTypeParams(t *testing.T) {
	tests := map[string]string{
		"List":          "List",
		"List[T any]":   "List",
		"Map[K, V any]": "Map",
	}

	for name, want := range tests {
		if got := trimTypeParams(name); got != want {
			t.Errorf("trimTypeParams(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestBodyLocalsAfterAClosingBrace(t *testing.T) {
	src := newSource("x.go", []byte(`package x

func Walk(ctor string) string {
	if ctor == "" {
		return ""
	} else if pkg, decl := split(ctor); decl != nil {
		_ = pkg
		return decl.Type
	}
	return ""
}
`))

	locals := bodyLocals(src, 2, 9)

	for _, name := range []string{"pkg", "decl"} {
		if !locals[name] {
			t.Errorf("%s was not bound, so it reads as a package the file reaches", name)
		}
	}
}
