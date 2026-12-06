package simpleparser

import (
	"strings"
	"testing"
)

func TestStrip(t *testing.T) {
	tests := []struct {
		line string
		code string
	}{
		{line: `s := "}"`, code: "s :="},
		{line: "s := `func f() {`", code: "s :="},
		{line: `c := '}'`, code: "c :="},
		{line: `x := 1 // } func`, code: "x := 1"},
		{line: `x := 1 /* } */ + 2`, code: "x := 1 + 2"},
		{line: "\tName string `json:\"a\"`", code: "Name string"},
		{line: "plain code", code: "plain code"},
	}

	for _, test := range tests {
		got, _, _ := strip(test.line, openState{})

		if len(got) != len(test.line) {
			t.Errorf("strip(%q) returned %d bytes for %d, which breaks the column mapping",
				test.line, len(got), len(test.line))
		}
		if fields := strings.Join(strings.Fields(got), " "); fields != test.code {
			t.Errorf("strip(%q) left %q, want the code %q", test.line, fields, test.code)
		}
		if strings.ContainsAny(got, "`\"'") || strings.Contains(got, "//") {
			t.Errorf("strip(%q) = %q, which still holds a literal or a comment", test.line, got)
		}
	}
}

func TestStripBlockCommentAcrossLines(t *testing.T) {
	first, _, open := strip("code /* start", openState{})
	if !open.comment {
		t.Error("strip() closed a block comment that was left open")
	}
	if strings.TrimSpace(first) != "code" {
		t.Errorf("strip() = %q, want the code before the comment", first)
	}

	second, _, open := strip("still comment */ code", openState{comment: true})
	if open.comment {
		t.Error("strip() left a block comment open past its end")
	}
	if strings.TrimSpace(second) != "code" {
		t.Errorf("strip() = %q, want the code after the comment", second)
	}
}

func TestStripRawStringAcrossLines(t *testing.T) {
	first, _, open := strip("const header = `stateDiagram-v2", openState{})
	if !open.raw {
		t.Error("strip() closed a raw string that was left open")
	}
	if strings.TrimSpace(first) != "const header =" {
		t.Errorf("strip() = %q", first)
	}

	middle, _, open := strip("    state workflow {", open)
	if !open.raw {
		t.Error("strip() closed a raw string on a line that did not close it")
	}
	if strings.TrimSpace(middle) != "" {
		t.Errorf("strip() left %q of a raw string as code", middle)
	}

	last, _, open := strip("`", open)
	if open.raw {
		t.Error("strip() left a raw string open past its end")
	}
	if strings.TrimSpace(last) != "" {
		t.Errorf("strip() = %q", last)
	}
}

func TestSourceInsideARawString(t *testing.T) {
	src := newSource("x.go", []byte("var t = `\nfunc notAFunc() {\n}\n`\n\nfunc Real() {\n}\n"))

	if got := strings.TrimSpace(src.codeLine(1)); got != "" {
		t.Errorf("codeLine(1) = %q, want the raw string blanked", got)
	}
	if got := strings.TrimSpace(src.codeLine(2)); got != "" {
		t.Errorf("codeLine(2) = %q, want the raw string blanked", got)
	}
	if got := strings.TrimSpace(src.codeLine(5)); got != "func Real() {" {
		t.Errorf("codeLine(5) = %q", got)
	}
}

func TestSourceSplit(t *testing.T) {
	src := newSource("x.go", []byte("\tParent string // `extends Name`, for printing\n"))

	code, comment := src.split(0)
	if code != "\tParent string " {
		t.Errorf("split() code = %q", code)
	}
	if comment != "// `extends Name`, for printing" {
		t.Errorf("split() comment = %q", comment)
	}
}

func TestSourceText(t *testing.T) {
	src := newSource("x.go", []byte("one\ntwo\nthree\n"))

	if got := src.text(0, 1); got != "one\ntwo" {
		t.Errorf("text(0, 1) = %q", got)
	}
	if got := src.text(2, 99); got != "three\n" {
		t.Errorf("text(2, 99) = %q", got)
	}
	if got := src.text(2, 1); got != "" {
		t.Errorf("text(2, 1) = %q, want it empty", got)
	}
}
