package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"

	"github.com/titpetric/tools/splint/commands/configcmd"
	"github.com/titpetric/tools/splint/commands/coverage"
	"github.com/titpetric/tools/splint/commands/diff"
	"github.com/titpetric/tools/splint/commands/docs"
	"github.com/titpetric/tools/splint/commands/sizes"
	testcmd "github.com/titpetric/tools/splint/commands/test"
	"github.com/titpetric/tools/splint/coverprofile"
	"github.com/titpetric/tools/splint/linters"
	"github.com/titpetric/tools/splint/linters/modcheck"
	"github.com/titpetric/tools/splint/mdfmt"
	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/model/loader"
	"github.com/titpetric/tools/splint/parsers/analyzer"
	"github.com/titpetric/tools/splint/parsers/simpleparser"
	"github.com/titpetric/tools/splint/pkg/splint"
	"github.com/titpetric/tools/splint/render"
	"github.com/titpetric/tools/splint/report"
	"github.com/titpetric/tools/splint/schema"
	"github.com/titpetric/tools/splint/yamlprose"
)

// Exit codes: nothing found, something found. The run itself failing,
// which main reports as 2.
const (
	exitClean = 0
	exitFound = 1
)

// run parses the tree, lints the document and writes the report.
//
// The report goes to w and anything said along the way goes to progress. The
// two are one stream for splint fix, whose whole output is what it rewrote,
// and two for splint --fix, where w is holding a report a program parses: a
// line of progress inside that report makes a line of invalid JSON.
func run(ctx context.Context, args []string, w, progress io.Writer) (int, error) {
	// splint test forwards the flags it does not know to go test, so it reads
	// its own command line rather than the pflag set every other command
	// shares.
	if len(args) > 0 && args[0] == commandTest {
		return runTest(ctx, args[1:], w, progress)
	}

	cfg, err := parseOptions(args)
	if err != nil {
		return 0, err
	}
	if cfg.help {
		return exitClean, writeHelp(w, helpSpec(cfg))
	}

	// The setup screen edits one file and parses no tree.
	if cfg.command == commandConfig {
		return exitClean, configcmd.Run(ctx, cfg.options.SourcePath, w)
	}

	// A fix is a rewrite of the tree. A report after a rewrite has to
	// describe what the rewrite left. Both paths fix first and parse after.
	if cfg.command == commandFix {
		if _, err := runFix(ctx, cfg, w); err != nil {
			return 0, err
		}
		return exitClean, nil
	}

	// A diff is between two documents already on disk; the run parses no tree.
	// The JSON is one line, the shape worktree reads.
	if cfg.command == commandDiff {
		result, err := diff.Load(cfg.oldFile, cfg.newFile, cfg.diffOptions)
		if err != nil {
			return 0, err
		}
		if cfg.data() {
			encoded, err := json.Marshal(result)
			if err != nil {
				return 0, err
			}
			_, err = fmt.Fprintln(w, string(encoded))
			return exitClean, err
		}
		return exitClean, diff.Write(w, result, cfg.options.Verbose)
	}

	selected, unknown := linters.Named(cfg.linters...)
	if len(unknown) > 0 {
		return 0, fmt.Errorf("no such linter: %s (have %s)", strings.Join(unknown, ", "), strings.Join(linters.Names(), ", "))
	}

	if cfg.offline {
		offline(selected)
	}

	if cfg.fix {
		if _, err := runFix(ctx, cfg, progress); err != nil {
			return 0, err
		}
	}

	root, err := document(ctx, cfg)
	if err != nil {
		return 0, err
	}

	if err := configure(selected, cfg, root); err != nil {
		return 0, err
	}

	if cfg.coverageProfile != "" {
		if err := coverprofile.Apply(root, cfg.coverageProfile); err != nil {
			return 0, err
		}
	}

	if cfg.output != "" {
		if err := loader.Save(cfg.output, written(root, cfg)); err != nil {
			return 0, err
		}
	}

	// docs and coverage render the document and skip the lint. The docs get
	// the parse whole, because the examples they print are in the test
	// packages; the coverage report gets what a written document would hold,
	// so a run over a parse reports what a run over --input would.
	if cfg.command == commandDocs {
		return exitClean, docs.Write(w, root, docs.Options{
			Format:      cfg.render,
			Split:       cfg.split,
			OutDir:      cfg.out,
			StripPrefix: cfg.stripPrefix,
			Model:       cfg.modelMode,
			Hide:        cfg.hide,
			Root:        cfg.docsRoot,
			Title:       cfg.docsTitle,
			Symbol:      cfg.docsSymbol,
			Verbose:     cfg.options.Verbose,
		})
	}

	if cfg.command == commandSizes {
		if cfg.render == "d2" {
			return exitClean, sizes.WriteD2(w, root.Packages)
		}
		return exitClean, sizes.Write(w, root.Packages)
	}

	if cfg.command == commandCoverage {
		reported := written(root, cfg)
		if cfg.data() {
			return exitClean, writeData(w, cfg, coverage.Data(reported, cfg.options.Verbose))
		}
		return exitClean, coverage.Write(w, reported, coverage.Options{
			Template: cfg.template,
			Verbose:  cfg.options.Verbose,
		})
	}

	if cfg.schema {
		return exitClean, schema.Write(w, root, schema.Options{StripPrefix: cfg.stripPrefix})
	}

	reports := make([]model.LintReport, 0, len(selected))
	for _, linter := range selected {
		one, err := linter.Lint(ctx, root)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", linter.Name(), err)
		}
		reports = append(reports, one)
	}

	// The statistics are what the linters measured, a different question from
	// what they found: a run that requests one does not get the other.
	if cfg.stats {
		if cfg.data() {
			return exitClean, writeData(w, cfg, measured(reports))
		}
		return exitClean, render.Stats(w, reports)
	}

	result := report.New(reports...)
	if cfg.data() {
		if err := writeData(w, cfg, result); err != nil {
			return 0, err
		}
	} else if err := render.Issues(w, result); err != nil {
		return 0, err
	}

	if result.Len() > 0 {
		return exitFound, nil
	}
	return exitClean, nil
}

// runTest reads the command line splint test takes and runs the tests a
// change reaches.
func runTest(ctx context.Context, args []string, w, progress io.Writer) (int, error) {
	opts, help, err := testcmd.ParseOptions(args)
	if err != nil {
		return 0, err
	}
	if help {
		return exitClean, testcmd.WriteHelp(w)
	}
	return testcmd.Run(ctx, opts, w, progress)
}

// written is the document as a file holds it. The linters read every test file
// of the tree; a reader of the document gets them only under --include-tests.
func written(root *model.DocumentRoot, cfg *config) *model.DocumentRoot {
	if cfg.includeTests {
		return root
	}
	return root.WithoutTests()
}

// document is the tree as the options request it: read back from a file when
// --input names one, and parsed otherwise.
//
// The markdown comes from this one place rather than from each parser. Both
// parsers read Go and neither reads prose. A walk for "*.md" is the same
// walk either way.
func document(ctx context.Context, cfg *config) (*model.DocumentRoot, error) {
	root, err := parsed(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// A document loaded from a file holds the prose it was saved with. A
	// walk here would read the markdown as it stands now and attach it to a
	// document describing the tree as it stood then.
	if cfg.input != "" || !cfg.options.IncludeProse {
		return root, nil
	}

	// Markdown and YAML, because a configuration file holds writing too: a
	// comment explaining a decision. A desc or a help field somebody
	// reads in a help page.
	path, recursive := proseRoot(cfg.options)
	for _, read := range []func(string, bool) ([]*model.ProseFile, error){
		mdfmt.Prose,
		yamlprose.Prose,
	} {
		prose, err := read(path, recursive)
		if err != nil {
			return nil, err
		}
		for _, file := range prose {
			root.AddProse(file)
		}
	}

	return root, nil
}

// proseRoot is where the markdown walk starts and whether it reads below that.
//
// The walk follows the pattern and not the source path: a run naming one
// package measures the writing of that package, and a repository README is no
// part of it. Reading both put the README's shapes in the count of every
// package and reported them at a line in the Go.
func proseRoot(options splint.Options) (string, bool) {
	pattern := strings.TrimPrefix(options.Pattern, "./")

	recursive := strings.HasSuffix(pattern, "...")
	if recursive {
		pattern = strings.TrimSuffix(strings.TrimSuffix(pattern, "..."), "/")
	}

	if pattern == "" || pattern == "." {
		return options.SourcePath, recursive
	}
	return filepath.Join(options.SourcePath, pattern), recursive
}

// parsed is the Go half of the document.
func parsed(ctx context.Context, cfg *config) (*model.DocumentRoot, error) {
	if cfg.input != "" {
		return loader.Load(cfg.input)
	}

	parser, err := parserFor(cfg)
	if err != nil {
		return nil, err
	}
	return parser.Parse(ctx)
}

// parserFor returns the parser the options name.
//
// Both parsers build the same way and return the same document. This is
// the whole of what selecting one costs.
func parserFor(cfg *config) (splint.Parser, error) {
	switch cfg.parser {
	case analyzer.ParserName:
		return analyzer.New(cfg.options), nil
	case simpleparser.ParserName:
		return simpleparser.New(cfg.options), nil
	}
	return nil, fmt.Errorf("no such parser: %s (have %s, %s)", cfg.parser, analyzer.ParserName, simpleparser.ParserName)
}

// offline takes the linters off the network. modcheck is the one that reaches
// it. It queries the size of a module, which the cache holds from earlier
// runs that made the query.
func offline(selected []model.Linter) {
	for _, linter := range selected {
		module, ok := linter.(*modcheck.Linter)
		if !ok || module.Proxy == nil {
			continue
		}
		module.Proxy.Offline = true
	}
}

// measurement is what one linter measured, which is the table it would have
// drawn and the numbers behind it.
type measurement struct {
	Linter     string             `json:"Linter" yaml:"Linter"`
	Metrics    model.LintMetrics  `json:"Metrics,omitzero" yaml:"Metrics,omitempty"`
	Statistics []model.Statistics `json:"Statistics,omitempty" yaml:"Statistics,omitempty"`
}

// measured is what every linter of a run measured.
func measured(reports []model.LintReport) []measurement {
	out := make([]measurement, 0, len(reports))

	for _, one := range reports {
		if one == nil {
			continue
		}
		out = append(out, measurement{
			Linter:     one.Linter(),
			Metrics:    one.Metrics(),
			Statistics: one.Statistics(),
		})
	}

	return out
}

// writeData writes what a rendering would have drawn, for a reader that is a
// program.
//
// One data model answers both: every field holds a json and a yaml tag
// naming the same key. A severity is a text marshaller, which both
// encoders read. The encoder indents the JSON, because a person who opens a
// document reads it.
func writeData(w io.Writer, cfg *config, value any) error {
	if cfg.yaml {
		encoder := yaml.NewEncoder(w)
		defer encoder.Close()
		return encoder.Encode(value)
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

// data reports that the run requests the findings as data with no rendering.
func (c *config) data() bool {
	return c.json || c.yaml
}
