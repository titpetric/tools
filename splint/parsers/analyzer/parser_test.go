package analyzer_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/parsers/analyzer"
	"github.com/titpetric/tools/splint/pkg/splint"
)

func TestParseRestoresTheWorkingDirectory(t *testing.T) {
	before, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	options := splint.NewOptions()
	options.SourcePath = "../../testdata"
	options.Pattern = "./..."

	if _, err := analyzer.New(options).Parse(context.Background()); err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	after, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Errorf("Parse() left the process in %s, want %s", after, before)
	}
}

func TestParseOfANonExistentTree(t *testing.T) {
	before, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	options := splint.NewOptions()
	options.SourcePath = "../../testdata/nowhere"

	if _, err := analyzer.New(options).Parse(context.Background()); err == nil {
		t.Fatal("Parse() read a tree that does not exist")
	}

	after, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Errorf("Parse() left the process in %s, want %s", after, before)
	}
}

var methodTree = map[string]string{
	"go.mod": "module example.com/tree\n\ngo 1.27.0\n",
	"x/config.go": `package x

// Config is a setting with one question to ask of it.
type Config struct{}

// Enabled answers it.
func (c Config) Enabled() bool { return true }
`,
	"x/client.go": `package x

// Client holds a config it asks.
type Client struct{ config Config }

// Open builds a client.
func Open() *Client { return &Client{} }

// Close closes it.
func (c *Client) Close() error { return nil }

// Ping asks the config through the field.
func (c *Client) Ping() bool { return c.config.Enabled() }
`,
	"x/client_test.go": `package x

import "testing"

func TestClose(t *testing.T) {
	c := Open()
	_ = c.Close()
}
`,
	"y/y.go": `package y

import "example.com/tree/x"

// Use reaches a method of another package through a local.
func Use() error {
	c := x.Open()
	return c.Close()
}
`,
}

func TestTestDefinitionHoldsNoNonTestDoc(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/x\n\ngo 1.27.0\n",
		"p/p.go":      "// Package p does things.\npackage p\n\n// Do returns.\nfunc Do() {}\n",
		"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestDo(t *testing.T) {}\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	options := splint.NewOptions()
	options.SourcePath = dir
	options.Pattern = "./..."
	options.IncludeTests = true

	doc, err := analyzer.New(options).Parse(context.Background())
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	for _, def := range doc.Packages {
		if def.TestPackage && def.Doc != "" {
			t.Errorf("the test definition holds %q from %s", def.Doc, def.DocFile)
		}
	}
}

func TestMethodReferences(t *testing.T) {
	dir := t.TempDir()
	for name, content := range methodTree {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	options := splint.NewOptions()
	options.SourcePath = dir
	options.Pattern = "./..."
	options.IncludeTests = true
	options.IncludeImports = true

	doc, err := analyzer.New(options).Parse(context.Background())
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	ping := findFunc(t, doc, "x", "Ping")
	if got := ping.Globals["Config"]; !slices.Contains(got, "Enabled") {
		t.Errorf("Ping Globals[Config] = %v, want Enabled", got)
	}

	testClose := findFunc(t, doc, "x_test", "TestClose")
	if got := testClose.Globals["Client"]; !slices.Contains(got, "Close") {
		t.Errorf("TestClose Globals[Client] = %v, want Close", got)
	}
	if _, ok := testClose.Globals["Open"]; !ok {
		t.Errorf("TestClose Globals = %v, want the bare Open in it", testClose.Globals)
	}

	use := findFunc(t, doc, "y", "Use")
	if got := use.References["x"]; !slices.Contains(got, "Client.Close") {
		t.Errorf("Use References[x] = %v, want Client.Close", got)
	}
}

func findFunc(t *testing.T, doc *model.DocumentRoot, pkg, name string) *model.Declaration {
	t.Helper()

	for _, def := range doc.Packages {
		if def.Package.Package != pkg {
			continue
		}
		for _, decl := range def.Funcs {
			if decl.Name == name {
				return decl
			}
		}
	}

	t.Fatalf("no %s.%s in the document", pkg, name)
	return nil
}
