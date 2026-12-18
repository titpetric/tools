package main

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/pflag"

	"github.com/titpetric/tools/splint/commands/diff"
	"github.com/titpetric/tools/splint/commands/docs"
	"github.com/titpetric/tools/splint/linters"
	"github.com/titpetric/tools/splint/linters/prose"
	"github.com/titpetric/tools/splint/parsers/analyzer"
	"github.com/titpetric/tools/splint/parsers/simpleparser"
	"github.com/titpetric/tools/splint/pkg/splint"
)

const saveFile = "splint.json"

const (
	commandLint     = "lint"
	commandFix      = "fix"
	commandDocs     = "docs"
	commandCoverage = "coverage"
	commandDiff     = "diff"
	commandSizes    = "sizes"
	commandTest     = "test"
	commandConfig   = "config"
)

type config struct {
	command string

	fix bool

	markdownOnly bool

	options splint.Options

	parser      string
	parserNamed bool

	input  string
	output string

	coverageProfile string

	includeTests bool

	schema bool
	stats  bool

	render string
	split  bool
	out    string

	hide      []string
	modelMode bool

	docsRoot  string
	docsTitle string

	docsSymbol string

	template string

	oldFile     string
	newFile     string
	diffOptions diff.Options

	offline bool

	stripPrefix []string

	linters []string

	json bool
	yaml bool

	save  bool
	flags *pflag.FlagSet

	help bool
}

func parseOptions(args []string) (*config, error) {
	name, args := verb(args)
	cfg := &config{command: name, options: splint.NewOptions(), parser: analyzer.ParserName}

	var selected, strip, hide string
	fs := pflag.NewFlagSet("splint", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVarP(&cfg.options.SourcePath, "source", "C", cfg.options.SourcePath, "read the tree at `PATH`")
	fs.StringVarP(&cfg.options.SourcePath, "i", "i", cfg.options.SourcePath, "read the tree at `PATH` (legacy alias for --source)")
	_ = fs.MarkHidden("i")
	fs.StringVar(&cfg.parser, "parser", cfg.parser, "read the tree with `NAME`: "+analyzer.ParserName+" or "+simpleparser.ParserName)
	fs.StringVar(&cfg.input, "input", "", "read the document at `FILE` and skip the parse")
	fs.StringVar(&cfg.output, "output", "", "write the parsed document to `FILE`")
	fs.BoolVar(&cfg.fix, "fix", false, "rewrite imports and comments to the house rules, format every file, then lint what is left")
	fs.BoolVar(&cfg.markdownOnly, "markdown", false, "fix: write the markdown in one format and leave the Go alone")
	fs.BoolVar(&cfg.save, "save", false, "write the parsed document to "+saveFile+" beside the tree, and run no linter")
	fs.StringVar(&cfg.coverageProfile, "append-coverage", "", "fold the Go coverage profile at `FILE` into the parsed document")
	fs.BoolVar(&cfg.schema, "schema", false, "write the document as a JSON Schema and skip the linters")
	fs.BoolVar(&cfg.stats, "stats", false, "write what the linters measured")
	fs.BoolVar(&cfg.offline, "offline", false, "do not ask the module proxy, and read the sizes from the cache")
	fs.StringVar(&strip, "strip-prefix", "", "strip the package prefixes in `LIST` from schema and split file names, comma separated")
	fs.StringVar(&cfg.render, "render", docs.FormatMarkdown, "write the docs as `FORMAT`: markdown, spec, imports, puml, config or json; sizes takes json or d2")
	fs.BoolVar(&cfg.split, "split", false, "write the docs as one markdown file per package under --out")
	fs.StringVar(&cfg.out, "out", ".", "write the split docs under `DIR`")
	fs.StringVar(&hide, "hide", "", "leave the types in `LIST` out of the puml diagram, comma separated")
	fs.StringVar(&cfg.docsRoot, "root", "", "open the docs on the type `NAME` and render them as a config reference")
	fs.StringVar(&cfg.docsTitle, "title", "", "print `TEXT` as the heading of the root type")
	fs.BoolVar(&cfg.modelMode, "model", false, "draw the puml data model alone: no functions and no interfaces")
	fs.StringVar(&cfg.template, "template", "", "render the coverage report through the text/template at `FILE`")
	fs.StringVar(&cfg.oldFile, "old", "", "diff: the document of the older revision at `FILE`")
	fs.StringVar(&cfg.newFile, "new", "", "diff: the document of the newer revision at `FILE`")
	fs.BoolVar(&cfg.diffOptions.IncludeInternal, "include-internal", false, "diff: compare the internal packages as well")
	fs.BoolVar(&cfg.diffOptions.IncludeIndirect, "include-indirect", false, "diff: compare the indirect go.mod requirements as well")
	fs.BoolVar(&cfg.diffOptions.IncludeUnexported, "include-unexported", false, "diff: compare the unexported declarations as well, reported but never breaking")
	fs.StringVar(&selected, "linters", "", "run the linters in `LIST`, comma separated: "+strings.Join(linters.Names(), ", "))
	fs.BoolVar(&cfg.json, "json", false, "write the findings or the measurements as JSON")
	fs.BoolVar(&cfg.yaml, "yaml", false, "write the findings or the measurements as YAML")
	fs.BoolVar(&cfg.includeTests, "include-tests", false, "keep the test packages and the test files in the written document")
	fs.BoolVar(&cfg.options.IncludeSources, "include-sources", false, "keep the source of every declaration")
	fs.BoolVarP(&cfg.options.Verbose, "verbose", "v", false, "say what is being read")
	fs.BoolVarP(&cfg.help, "help", "h", false, "print this help")

	if err := fs.Parse(args); err != nil {
		if err == pflag.ErrHelp {
			cfg.help = true
			return cfg, nil
		}
		return nil, err
	}

	fs.Visit(func(given *pflag.Flag) {
		if given.Name == "parser" {
			cfg.parserNamed = true
		}
	})

	if cfg.json && cfg.yaml {
		return nil, fmt.Errorf("--json and --yaml are two encodings of one answer: ask for one")
	}

	if cfg.coverageProfile != "" && cfg.input != "" {
		return nil, fmt.Errorf("--append-coverage folds a profile into a parse, and --input reads a saved document: ask for one")
	}

	if (cfg.fix || cfg.command == commandFix) && cfg.input != "" {
		return nil, fmt.Errorf("a fix rewrites the tree and --input reads a saved document: ask for one")
	}

	if cfg.command == commandDiff && (cfg.oldFile == "" || cfg.newFile == "") {
		return nil, fmt.Errorf("splint diff compares two documents: both --old and --new are required")
	}

	if rest := fs.Args(); len(rest) > 0 {
		last := rest[len(rest)-1]
		switch {
		case cfg.command == commandDocs && len(rest) > 1:
			cfg.docsSymbol = last
			cfg.options.Pattern = rest[len(rest)-2]
		case cfg.command == commandDocs && symbolQuery(last):
			cfg.docsSymbol = last
		default:
			cfg.options.Pattern = last
		}
	}
	cfg.linters = commaList(selected)
	cfg.stripPrefix = commaList(strip)
	cfg.hide = commaList(hide)
	cfg.flags = fs

	if cfg.save && cfg.output == "" {
		cfg.output = filepath.Join(cfg.options.SourcePath, saveFile)
	}

	if cfg.save {
		cfg.linters = []string{"none"}
	}

	if cfg.schema || cfg.command == commandDocs {
		cfg.options.IncludeSources = true
	}

	cfg.options.IncludeTests = true

	cfg.options.IncludeImports = true

	cfg.options.IncludeTestFacts = true

	cfg.options.IncludeProse = holdsProse(cfg)

	return cfg, nil
}

func holdsProse(cfg *config) bool {
	selected, _ := linters.Named(cfg.linters...)
	for _, one := range selected {
		if one.Name() == prose.Name {
			return true
		}
	}
	return false
}

func symbolQuery(arg string) bool {
	if strings.Contains(arg, "/") {
		return false
	}
	r, _ := utf8.DecodeRuneInString(arg)
	return unicode.IsUpper(r)
}

func verb(args []string) (string, []string) {
	if len(args) == 0 {
		return commandLint, args
	}

	switch args[0] {
	case commandFix, commandLint, commandDocs, commandCoverage, commandDiff, commandSizes, commandConfig:
		return args[0], args[1:]
	}

	return commandLint, args
}

func commaList(value string) []string {
	var out []string

	for _, entry := range strings.Split(value, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			out = append(out, entry)
		}
	}

	return out
}

func helpSpec(cfg *config) spec {
	return spec{
		Name:    "splint",
		Tagline: "a linting framework over a data model of Go source",
		Usage: []string{
			"splint [flags] [pattern]",
			"splint fix [flags] [pattern]",
			"splint docs [flags] [pattern] [Symbol[.Method]]",
			"splint coverage [flags] [pattern]",
			"splint sizes [flags] [pattern]",
			"splint diff --old FILE --new FILE [flags]",
			"splint test [flags] [pattern] [-- go test flags]",
			"splint config [flags]",
		},
		Commands: []command{
			{commandLint, "report what the linters found. This is what a command line naming no verb does"},
			{commandFix, "rewrite imports and comments to the house rules, and format every file"},
			{commandDocs, "render the tree as an API reference: markdown, a spec, an import list, plantuml or a config reference"},
			{commandCoverage, "report the coverage the document carries, per function and per package"},
			{commandDiff, "compare the exported API and the go.mod of two documents"},
			{commandSizes, "report every file with its byte size, the per directory totals and a histogram, as JSON"},
			{commandTest, "run the Go tests a change reaches, comparing the working tree with HEAD"},
			{commandConfig, "edit .splint.yml in a terminal setup screen, covering every section"},
		},
		Description: `The pattern is "." for the package in the source path and "./..." for
everything below it, which is how every other tool here spells it.

What is written depends on who is reading. A terminal gets a summary of what
each linter found and then the findings, in colour. Anything else gets one
GitHub Actions workflow command per finding, which is what puts one on the
file and the line of a pull request review.

The ast parser is the default. The simple parser reads the source without
building a syntax tree: it produces the same document, reads source that does
not compile, and is an order of magnitude quicker.`,
		Flags: cfg.flags,
		Examples: []example{
			{"splint ./...", "lint everything below here"},
			{"splint fix ./...", "rewrite imports and comments to the house rules, format files, and report nothing"},
			{"splint --fix ./...", "rewrite and format, then report what is left"},
			{"splint --save ./...", "write the parsed document to " + saveFile + ", and lint nothing"},
			{"splint --input " + saveFile, "lint a document read back, without parsing the tree"},
			{"splint --save --append-coverage=pkg.cov ./...", "write the document with the coverage of every function in it"},
			{"splint docs ./... > docs/api.md", "the API reference of the tree"},
			{"splint docs --render puml ./...", "a plantuml diagram of the types"},
			{"splint docs --split --out docs/api --strip-prefix github.com/titpetric ./...", "one markdown file per package"},
			{"splint docs --root Config --title \"# Configuration\" .", "a config reference from one type down"},
			{"splint docs . Client.Close", "one symbol, godoc style, and how many tests reach it"},
			{"splint docs -v ./... Open", "the same, listing every reference to it, tests and product code"},
			{"splint coverage --append-coverage=pkg.cov ./...", "fold a profile into a parse and report it"},
			{"splint coverage --input " + saveFile + " --template docs/testing-coverage.md.tpl", "the report of a document already written"},
			{"splint diff --old old.json --new new.json", "what a release takes away"},
			{"splint --linters none --output model.json ./...", "extract a document and judge nothing"},
			{"splint --stats ./...", "what the linters measured"},
			{"splint --json ./...", "the findings as data, for a program to read"},
			{"splint --linters godoc,imports ./...", fmt.Sprintf("run two of the %d linters", len(linters.Names()))},
			{"splint --offline ./...", "read what a module weighs from the cache, and ask nobody"},
			{"splint test ./...", "run the tests the working tree changed"},
			{"splint test --split ./pkg", "one go test invocation per changed test in a package"},
			{"splint test --base origin/main ./...", "run the tests a branch changed, against main"},
			{"splint test ./... -count=1 -timeout 2m", "forward flags to every go test invocation"},
		},
		Notes: `splint fix rewrites the import block of every file that does not hold the
one the rules describe: the groups in order, one declaration per file, an
import nothing reaches taken out, and an import a name needs put in. It reads
.splint.yml beside the tree for the group order, the company prefixes and the
names the tree cannot place on its own, applies the comment policy, and writes
every markdown file in one format. It counts the files whose import block
changed under imports.fixed in splint.yml under the user configuration
directory, which is where a count of what this machine has done belongs rather
than beside the tree. It never writes go.mod and never touches a generated
file. A file holding a name nothing can place is left alone, and splint ./...
says which name.

Every file it reads is formatted, which is gofmt through go/format: the block
is this command's rule and the rest of the file is gofmt's, and nothing else
here runs it. A run says which files it rewrote and which it only formatted. A
file that does not parse keeps its block and is not formatted.

The fixer reads the tree with the simple parser unless --parser names one: a
file that is missing an import it needs does not compile, and that is the file
the fixer is there to repair. A file that imports nothing is valid Go and is
left alone.

splint docs renders the tree as an API reference instead of linting it: the
package godoc, every exported declaration behind a details fold, and the
godoc examples printed whole. splint coverage reports the coverage a document
carries, which --append-coverage folds in; --template renders a page from the
.Functions and .Packages tables instead of printing the function table.

Every run parses the tree. --input is the one way to read a document that was
already written, so a run is never answered by a file left behind by an
earlier one.

--save writes ` + saveFile + ` beside the source tree, whichever tree -C
points the parse at. --output names another file, resolved against the
directory the command was run in.

splint test compares the working tree with HEAD, or the revision --base names,
and keeps the functions whose signature or body moved. A changed test runs
itself, a changed benchmark runs under -benchtime 10s, and a changed function
runs the tests that name it: Test<Func>, and for a method on type T every
Test<T>*. A test that reaches the function through a helper of its own package
runs too. Doc comments and type declarations are not changes: go build judges
a type, and a comment changes no behaviour. A flag splint does not know is
forwarded to every go test invocation, and --split runs every test in an
invocation of its own. The run writes one PASS or FAIL line per test.

Exits 1 when a linter found something, 2 when the run itself failed.`,
	}
}
