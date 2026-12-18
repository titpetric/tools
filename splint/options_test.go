package main

import (
	"testing"
)

func TestDocsSymbolArguments(t *testing.T) {
	tests := []struct {
		args    []string
		pattern string
		symbol  string
	}{
		{[]string{"docs", ".", "Counter.Add"}, ".", "Counter.Add"},
		{[]string{"docs", "./...", "Open"}, "./...", "Open"},
		{[]string{"docs", "Open"}, ".", "Open"},
		{[]string{"docs", "./..."}, "./...", ""},
		{[]string{"docs", "model"}, "model", ""},
		{[]string{"./...", "Open"}, "Open", ""},
	}

	for _, test := range tests {
		cfg, err := parseOptions(test.args)
		if err != nil {
			t.Fatalf("parseOptions(%v) error = %v", test.args, err)
		}
		if cfg.options.Pattern != test.pattern {
			t.Errorf("parseOptions(%v) pattern = %q, want %q", test.args, cfg.options.Pattern, test.pattern)
		}
		if cfg.docsSymbol != test.symbol {
			t.Errorf("parseOptions(%v) symbol = %q, want %q", test.args, cfg.docsSymbol, test.symbol)
		}
	}
}

func TestSourceFlag(t *testing.T) {
	for _, args := range [][]string{{"-C", "tree"}, {"-C=tree"}, {"--source", "tree"}, {"--source=tree"}, {"-i", "tree"}, {"--i", "tree"}, {"-i=tree"}} {
		cfg, err := parseOptions(args)
		if err != nil {
			t.Fatalf("parseOptions(%v) error = %v", args, err)
		}
		if cfg.options.SourcePath != "tree" {
			t.Errorf("parseOptions(%v) source = %q, want tree", args, cfg.options.SourcePath)
		}
	}
}

func TestVerboseFlag(t *testing.T) {
	for _, arg := range []string{"-v", "--verbose"} {
		cfg, err := parseOptions([]string{arg, "./..."})
		if err != nil {
			t.Fatalf("parseOptions(%s) error = %v", arg, err)
		}
		if !cfg.options.Verbose {
			t.Errorf("parseOptions(%s) did not set Verbose", arg)
		}
	}
}
