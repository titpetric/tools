package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	settings "github.com/titpetric/tools/splint/config"
)

func longFile(count int) string {
	var out strings.Builder
	out.WriteString("package long\n")
	for i := range count {
		out.WriteString("\nfunc f")
		out.WriteString(string(rune('a' + i%26)))
		out.WriteString(string(rune('a' + (i/26)%26)))
		out.WriteString(string(rune('a' + (i/676)%26)))
		out.WriteString("() int {\n\treturn ")
		out.WriteString(string(rune('0' + i%10)))
		out.WriteString("\n}\n")
	}
	return out.String()
}

func longTree(t *testing.T, dir, name, config string) string {
	t.Helper()

	root := filepath.Join(t.TempDir(), "tree")
	target := filepath.Join(root, dir)
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatalf("building the tree: %v", err)
	}
	write := func(path, body string) {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatalf("writing %s: %v", path, err)
		}
	}
	write(filepath.Join(root, "go.mod"), "module example.com/long\n\ngo 1.24\n")
	write(filepath.Join(target, name), longFile(200))
	if config != "" {
		write(settings.Path(root), config)
	}
	return root
}

func lint(t *testing.T, root string) string {
	t.Helper()

	var out, progress bytes.Buffer
	if _, err := run(context.Background(), []string{"-i", root, "./..."}, &out, &progress); err != nil {
		t.Fatalf("linting %s: %v", root, err)
	}
	return out.String()
}

func TestFilecheckCeilingIsTheDefaultWithNoConfig(t *testing.T) {
	report := lint(t, longTree(t, "parser", "parser.go", ""))

	if !strings.Contains(report, "filecheck/long") {
		t.Fatalf("a 600-line file was not reported:\n%s", report)
	}
	if !strings.Contains(report, "over the 400 a file") {
		t.Errorf("the message names a ceiling other than the default:\n%s", report)
	}
}

func TestFilecheckCeilingFromTheConfig(t *testing.T) {
	root := longTree(t, "parser", "parser.go", `filecheck:
  allow:
    - path: parser/*.go
      max-lines: 1500
`)
	if report := lint(t, root); strings.Contains(report, "filecheck/long") {
		t.Errorf("a file the config allowed was reported:\n%s", report)
	}

	tight := longTree(t, "parser", "parser.go", `filecheck:
  allow:
    - path: parser/*.go
      max-lines: 450
`)
	report := lint(t, tight)
	if !strings.Contains(report, "over the 450 a file") {
		t.Errorf("the message does not name the ceiling that applied:\n%s", report)
	}
}

func TestFilecheckCeilingOffForAPath(t *testing.T) {
	root := longTree(t, "internal/generated", "api.go", `filecheck:
  allow:
    - path: internal/generated/*.go
      max-lines: 0
`)
	if report := lint(t, root); strings.Contains(report, "filecheck/long") {
		t.Errorf("a file the config took the rule off was reported:\n%s", report)
	}
}

func TestFilecheckCeilingLeavesTheRestOfTheTree(t *testing.T) {
	root := longTree(t, "runner", "runner.go", `filecheck:
  allow:
    - path: parser/*.go
      max-lines: 1500
`)
	report := lint(t, root)
	if !strings.Contains(report, "filecheck/long") {
		t.Fatalf("a file no entry covers was not reported:\n%s", report)
	}
	if !strings.Contains(report, "over the 400 a file") {
		t.Errorf("the message names a ceiling other than the default:\n%s", report)
	}
}

func TestFilecheckConfigRefusedAtTheRoot(t *testing.T) {
	root := longTree(t, "parser", "parser.go", `filecheck:
  allow:
    - path: "parser/[.go"
      max-lines: 1500
`)
	var out, progress bytes.Buffer
	if _, err := run(context.Background(), []string{"-i", root, "./..."}, &out, &progress); err == nil {
		t.Fatalf("a malformed pattern was accepted, and the report was:\n%s", out.String())
	}
}
