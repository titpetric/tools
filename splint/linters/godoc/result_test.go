package godoc_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/linters/godoc"
	"github.com/titpetric/tools/splint/model"
)

// results runs the linter and returns the concrete report.
func results(t *testing.T, root *model.DocumentRoot) godoc.Results {
	t.Helper()

	out, err := godoc.New().Lint(context.Background(), root)
	require.NoError(t, err)

	report, ok := out.(godoc.Results)
	require.True(t, ok, "Lint() = %T", out)
	return report
}

func TestResult(t *testing.T) {
	result := godoc.Result{
		Rule:     godoc.RuleMissing,
		Symbol:   "Open",
		Kind:     model.FuncKind,
		Position: model.Position{Package: "x", File: "x.go", Line: 3},
		Message:  "missing",
	}
	assert.Equal(t, "Open", result.Symbol)
	assert.Equal(t, "func", result.Kind.String())
}

func TestResult_Issue(t *testing.T) {
	issue := godoc.Result{
		Rule:     godoc.RuleMissing,
		Symbol:   "Open",
		Kind:     model.FuncKind,
		Position: model.Position{Package: "x", File: "x.go", Line: 3},
		Message:  "missing",
	}.Issue()

	assert.Equal(t, godoc.Name, issue.Linter)
	assert.Equal(t, godoc.RuleMissing, issue.Rule)
	assert.Equal(t, model.SeverityWarn, issue.Severity)
	assert.Equal(t, "Open", issue.Symbol)
	assert.Equal(t, "func", issue.Attrs["kind"])
}

func TestResults(t *testing.T) {
	root := document(model.Package{Package: "x", Path: "./x"}, model.DeclarationList{
		{Kind: model.FuncKind, Name: "Open", File: "x.go", Line: 3},
	}, nil)

	report := results(t, root)
	assert.Equal(t, godoc.Name, report.Linter())
	assert.Equal(t, 1, report.Len())
}

func TestResults_Linter(t *testing.T) {
	report := results(t, document(model.Package{Package: "x"}, nil, nil))
	assert.Equal(t, godoc.Name, report.Linter())
}

func TestResults_Len(t *testing.T) {
	report := results(t, document(model.Package{Package: "x"}, model.DeclarationList{
		{Kind: model.FuncKind, Name: "Open", File: "x.go", Line: 3},
	}, nil))
	assert.Equal(t, 1, report.Len())
}

func TestResults_All(t *testing.T) {
	report := results(t, document(model.Package{Package: "x"}, model.DeclarationList{
		{Kind: model.FuncKind, Name: "Open", File: "x.go", Line: 3},
	}, nil))

	count := 0
	for range report.All() {
		count++
	}
	assert.Equal(t, 1, count)
}

func TestResults_Metrics(t *testing.T) {
	report := results(t, document(model.Package{Package: "x", Path: "./x"}, model.DeclarationList{
		{Kind: model.FuncKind, Name: "Open", File: "x.go", Line: 3},
	}, nil))

	metrics := report.Metrics()
	assert.Len(t, metrics.Packages, 1)
}

func TestResults_Statistics(t *testing.T) {
	report := results(t, document(model.Package{Package: "x", Path: "./x"}, model.DeclarationList{
		{Kind: model.FuncKind, Name: "Open", File: "x.go", Line: 3},
	}, nil))

	tables := report.Statistics()
	require.Len(t, tables, 1)
	assert.Contains(t, tables[0].Labels, "None")
	assert.Contains(t, tables[0].Labels, "Markdown")
	assert.Len(t, tables[0].Rows, 1)
}
