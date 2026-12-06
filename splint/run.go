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

const (
	exitClean = 0
	exitFound = 1
)

func run(ctx context.Context, args []string, w, progress io.Writer) (int, error) {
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

	if cfg.command == commandConfig {
		return exitClean, configcmd.Run(ctx, cfg.options.SourcePath, w)
	}

	if cfg.command == commandFix {
		if _, err := runFix(ctx, cfg, w); err != nil {
			return 0, err
		}
		return exitClean, nil
	}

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

func written(root *model.DocumentRoot, cfg *config) *model.DocumentRoot {
	if cfg.includeTests {
		return root
	}
	return root.WithoutTests()
}

func document(ctx context.Context, cfg *config) (*model.DocumentRoot, error) {
	root, err := parsed(ctx, cfg)
	if err != nil {
		return nil, err
	}

	if cfg.input != "" || !cfg.options.IncludeProse {
		return root, nil
	}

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

func parserFor(cfg *config) (splint.Parser, error) {
	switch cfg.parser {
	case analyzer.ParserName:
		return analyzer.New(cfg.options), nil
	case simpleparser.ParserName:
		return simpleparser.New(cfg.options), nil
	}
	return nil, fmt.Errorf("no such parser: %s (have %s, %s)", cfg.parser, analyzer.ParserName, simpleparser.ParserName)
}

func offline(selected []model.Linter) {
	for _, linter := range selected {
		module, ok := linter.(*modcheck.Linter)
		if !ok || module.Proxy == nil {
			continue
		}
		module.Proxy.Offline = true
	}
}

type measurement struct {
	Linter     string             `json:"Linter" yaml:"Linter"`
	Metrics    model.LintMetrics  `json:"Metrics,omitzero" yaml:"Metrics,omitempty"`
	Statistics []model.Statistics `json:"Statistics,omitempty" yaml:"Statistics,omitempty"`
}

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

func (c *config) data() bool {
	return c.json || c.yaml
}
