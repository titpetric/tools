package prose

import (
	"context"
	"fmt"

	"github.com/titpetric/tools/splint/model"
)

const Name = "prose"

const (
	RuleShape = "shape"

	RuleDensity = "density"

	RulePlacement = "placement"

	RuleSemicolon = "semicolon"
)

var Defaults = Options{Size: 2, Count: 3, Ratio: 10, Score: 15.13, Top: 25}

type Options struct {
	Baseline string

	Size int

	Count int
	Ratio float64
	Score float64

	Top int
}

type Linter struct {
	options Options
}

func New() *Linter {
	return &Linter{options: Defaults}
}

func (l *Linter) Configure(opts Options) {
	if opts.Baseline != "" {
		l.options.Baseline = opts.Baseline
	}
	if opts.Size > 0 {
		l.options.Size = opts.Size
	}
	if opts.Count > 0 {
		l.options.Count = opts.Count
	}
	if opts.Ratio > 0 {
		l.options.Ratio = opts.Ratio
	}
	if opts.Score > 0 {
		l.options.Score = opts.Score
	}
	if opts.Top > 0 {
		l.options.Top = opts.Top
	}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	structural := append(placementFindings(root.Prose), semicolonFindings(root.Prose)...)

	corpus := FromDocument(root)
	if len(corpus.Blocks) == 0 {
		return withStructural(&Results{}, structural), nil
	}

	path := l.options.Baseline
	if path == "" {
		return withStructural(&Results{}, structural), nil
	}

	baseline, err := LoadBaseline(path, l.options.Size)
	if err != nil {
		return nil, fmt.Errorf("measuring the baseline at %s: %w", path, err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	results := &Results{
		baseline: path,
		tree:     Measure(corpus.Docs()),
		corpus:   baseline.Density,
	}

	found := Compare(Count(corpus, l.options.Size), baseline.Counts, Limits{
		Count: l.options.Count,
		Ratio: l.options.Ratio,
		Score: l.options.Score,
	})

	results.dropped = len(found)
	if l.options.Top > 0 && l.options.Top < len(found) {
		found = found[:l.options.Top]
	}
	results.dropped -= len(found)

	for _, one := range found {
		results.add(Result{
			Rule:     RuleShape,
			Position: model.Position{File: one.File, Line: one.Line},
			Message:  shapeMessage(one),
		})
	}

	for _, one := range densityFindings(results.tree, baseline.Density) {
		results.add(one)
	}

	return withStructural(results, structural), nil
}

func withStructural(results *Results, structural []Result) *Results {
	for _, one := range structural {
		results.add(one)
	}
	return results
}
