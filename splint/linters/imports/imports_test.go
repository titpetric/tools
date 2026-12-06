package imports_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/titpetric/tools/splint/commands/fix"
	"github.com/titpetric/tools/splint/config"
	"github.com/titpetric/tools/splint/importfmt"
	"github.com/titpetric/tools/splint/linters/imports"
	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/parsers/analyzer"
	"github.com/titpetric/tools/splint/parsers/simpleparser"
	"github.com/titpetric/tools/splint/pkg/splint"
)

func lint(t *testing.T, set model.StringSet) []model.Issue {
	t.Helper()

	root := &model.DocumentRoot{Packages: model.DefinitionList{{
		Package: model.Package{Package: "x", Path: "./frontend/view"},
		Imports: set,
	}}}

	report, err := imports.New().Lint(context.Background(), root)
	if err != nil {
		t.Fatalf("Lint() error = %v", err)
	}
	return model.Issues(report)
}

func TestLinterFindsANameMeaningTwoThings(t *testing.T) {
	issues := lint(t, model.StringSet{
		"a.go": {`"example.com/one/model"`},
		"b.go": {`"example.com/two/model"`},
	})

	if len(issues) != 1 {
		t.Fatalf("reported %d issues, want 1", len(issues))
	}
	if !strings.Contains(issues[0].Message, "model") {
		t.Errorf("message = %q, want the colliding name in it", issues[0].Message)
	}
	if issues[0].Rule != imports.RuleCollision {
		t.Errorf("rule = %q", issues[0].Rule)
	}
	if issues[0].Position.Ref() != "frontend/view" {
		t.Errorf("position = %q, want the package", issues[0].Position.Ref())
	}
}

func TestLinterPassesAgreeingImports(t *testing.T) {
	issues := lint(t, model.StringSet{
		"a.go": {`"example.com/one/model"`, `"fmt"`},
		"b.go": {`"example.com/one/model"`},
		"c.go": {`two "example.com/two/model"`},
	})

	if len(issues) != 0 {
		t.Errorf("reported %d issues on imports that agree: %q", len(issues), issues[0].Message)
	}
}

func TestLinterOnTheRootPackage(t *testing.T) {
	root := &model.DocumentRoot{Packages: model.DefinitionList{{
		Package: model.Package{Package: "x", Path: "."},
		Imports: model.StringSet{
			"a.go": {`"example.com/one/model"`},
			"b.go": {`"example.com/two/model"`},
		},
	}}}

	report, err := imports.New().Lint(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	for issue := range report.All() {
		if issue.Position.Ref() != "." {
			t.Errorf("position = %q, want the module root", issue.Position.Ref())
		}
	}
}

const (
	inputDir  = "testdata/input"
	goldenDir = "testdata/golden"

	cgoFile = "cgo/cgo.go"
)

func TestFixGolden(t *testing.T) {
	for _, parser := range []string{simpleparser.ParserName, analyzer.ParserName} {
		t.Run(parser, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "tree")
			copyTree(t, inputDir, dir)

			plan := planFor(t, parser, dir)

			changed, _, err := fix.Apply(plan)
			require.NoError(t, err)

			wanted := []string{
				"blackbox/blackbox_test.go",
				cgoFile,
				"client/client_test.go",
				"comments.go",
				"dangle/dangle.go",
				"dangle/merged.go",
				"main.go",
				"moved/moved.go",
				"odd/empty.go",
				"odd/indented.go",
				"odd/oneline.go",
				"service1/handler/handler.go",
				"service2/storage/store.go",
				"unused.go",
			}
			sawCgo := slices.Contains(changed, cgoFile)
			if !sawCgo {
				wanted = slices.DeleteFunc(slices.Clone(wanted), func(name string) bool { return name == cgoFile })
			}
			assert.Equal(t, wanted, changed)

			assert.Equal(t, []fix.Skip{{
				Name: "broken/broken.go",
				Unresolved: []importfmt.Unresolved{
					{Name: "nope", Symbols: []string{"Value"}},
				},
			}}, plan.Skipped,
				"a file reaching a name nothing can place is left alone, and the skip says which name and which use")

			compareTree(t, goldenDir, dir, sawCgo)
		})
	}
}

func TestFixIsIdempotent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tree")
	copyTree(t, goldenDir, dir)

	plan := planFor(t, simpleparser.ParserName, dir)

	changed, formatted, err := fix.Apply(plan)
	require.NoError(t, err)
	assert.Empty(t, changed, "the formatter rewrote a tree it had already written")
	assert.Empty(t, formatted, "the formatter reformatted a tree it had already written")
}

func planFor(t *testing.T, parser, dir string) *fix.Plan {
	t.Helper()

	t.Setenv("GOFLAGS", "-mod=readonly")

	options := splint.Options{
		SourcePath:     dir,
		Pattern:        "./...",
		IncludeTests:   true,
		IncludeImports: true,
	}

	var (
		root *model.DocumentRoot
		err  error
	)
	switch parser {
	case analyzer.ParserName:
		root, err = analyzer.New(options).Parse(context.Background())
	default:
		root, err = simpleparser.New(options).Parse(context.Background())
	}
	require.NoError(t, err)

	settings := config.Default()
	return fix.Build(root, settings.ImportOptions(importfmt.Project(root)), settings.Imports.Aliases)
}

func compareTree(t *testing.T, golden, got string, sawCgo bool) {
	t.Helper()

	want, have := names(t, golden), names(t, got)
	assert.Equal(t, want, have, "the formatter wrote a different set of files than the golden tree holds")

	for _, name := range want {
		expected := read(t, filepath.Join(golden, name))
		if name == cgoFile && !sawCgo {
			expected = read(t, filepath.Join(inputDir, name))
		}
		actual := read(t, filepath.Join(got, name))
		if expected == actual {
			continue
		}
		t.Errorf("%s is not formatted the way testdata/golden says:\n--- want\n%s\n--- got\n%s", name, expected, actual)
	}
}

func names(t *testing.T, dir string) []string {
	t.Helper()

	var out []string
	require.NoError(t, filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)

		if relative == config.Filename {
			return nil
		}
		out = append(out, relative)
		return nil
	}))

	sort.Strings(out)
	return out
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()

	require.NoError(t, filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relative, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, relative)

		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	}))
}

func read(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func fixture(t *testing.T, dir string, tune func(*imports.Linter)) map[string][]model.Issue {
	t.Helper()

	options := splint.Options{
		SourcePath:     dir,
		Pattern:        "./...",
		IncludeTests:   true,
		IncludeImports: true,
	}

	root, err := simpleparser.New(options).Parse(context.Background())
	require.NoError(t, err)

	linter := imports.New()
	if tune != nil {
		tune(linter)
	}

	report, err := linter.Lint(context.Background(), root)
	require.NoError(t, err)

	byRule := map[string][]model.Issue{}
	for issue := range report.All() {
		byRule[issue.Rule] = append(byRule[issue.Rule], issue)
	}

	return byRule
}

func files(issues []model.Issue) []string {
	out := make([]string, 0, len(issues))
	for _, issue := range issues {
		out = append(out, issue.Position.Path())
	}
	return out
}

func TestRulesOverTheUnformattedFixture(t *testing.T) {
	byRule := fixture(t, inputDir, nil)

	assert.Equal(t, []string{
		"comments.go",
		"main.go",
		"unused.go",
		"blackbox/blackbox_test.go",
		"cgo/cgo.go",
		"client/client_test.go",
		"dangle/dangle.go",
		"dangle/merged.go",
		"moved/moved.go",
		"odd/empty.go",
		"odd/indented.go",
		"odd/oneline.go",
		"service1/handler/handler.go",
		"service2/storage/store.go",
	}, files(byRule[imports.RuleFormat]))

	for _, issue := range byRule[imports.RuleFormat] {
		assert.NotContains(t, []string{"generated.go", "goyaml.go", "whitebox/whitebox_test.go"},
			issue.Position.Path(), "a file a rewrite would damage was reported as fixable")
	}

	require.Len(t, byRule[imports.RuleUnused], 1)
	unused := byRule[imports.RuleUnused][0]
	assert.Equal(t, "unused.go", unused.Position.Path())
	assert.Equal(t, "sort", unused.Symbol)
	assert.Equal(t, model.SeverityError, unused.Severity)

	require.Len(t, byRule[imports.RuleUnresolved], 1)
	unresolved := byRule[imports.RuleUnresolved][0]
	assert.Equal(t, "broken/broken.go", unresolved.Position.Path())
	assert.Equal(t, "nope", unresolved.Symbol)
	assert.Equal(t, model.SeverityError, unresolved.Severity)
	assert.Contains(t, unresolved.Message, "nope.Value")
}

func TestAMovedPackageIsReportedAtItsNewPath(t *testing.T) {
	byRule := fixture(t, inputDir, nil)

	require.Len(t, byRule[imports.RuleMoved], 1)
	moved := byRule[imports.RuleMoved][0]
	assert.Equal(t, "moved/moved.go", moved.Position.Path())
	assert.Equal(t, "storage", moved.Symbol)
	assert.Equal(t, model.SeverityError, moved.Severity)
	assert.Contains(t, moved.Message, "example.com/imports/storage")
	assert.Contains(t, moved.Message, "example.com/imports/service2/storage")

	fix, ok := moved.Attr(imports.FixAttr)
	assert.True(t, ok, "a moved import is one command away")
	assert.Equal(t, imports.FixCommand, fix)

	assert.Empty(t, fixture(t, goldenDir, nil)[imports.RuleMoved])
}

func TestAPathThatDoesNotSpellItsPackage(t *testing.T) {
	for _, dir := range []string{inputDir, goldenDir} {
		byRule := fixture(t, dir, nil)

		for _, rule := range []string{imports.RuleFormat, imports.RuleUnused, imports.RuleUnresolved} {
			for _, issue := range byRule[rule] {
				assert.NotEqual(t, "goyaml.go", issue.Position.Path(),
					"%s reported %s on an import whose name the path does not spell", dir, rule)
			}
		}
	}
}

func TestAnIndirectRequirementIsNotASecondImport(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tree")
	copyTree(t, inputDir, dir)

	mod := filepath.Join(dir, "go.mod")
	require.NoError(t, os.WriteFile(mod, []byte(read(t, mod)+"\nrequire gopkg.in/yaml.v3 v3.0.1 // indirect\n"), 0o644))

	byRule := fixture(t, dir, nil)

	for _, rule := range []string{imports.RuleFormat, imports.RuleUnused, imports.RuleUnresolved} {
		for _, issue := range byRule[rule] {
			assert.NotEqual(t, "goyaml.go", issue.Position.Path(),
				"%s reported on a file whose import answers to a name a required module also ends in", rule)
		}
	}
}

func TestFixableIssuesSayWhatClearsThem(t *testing.T) {
	byRule := fixture(t, inputDir, nil)

	for _, issue := range byRule[imports.RuleFormat] {
		fix, ok := issue.Attr(imports.FixAttr)
		assert.True(t, ok, "%s carries no fix attribute", issue.Position.Path())
		assert.Equal(t, imports.FixCommand, fix)
	}

	for _, issue := range byRule[imports.RuleUnresolved] {
		_, ok := issue.Attr(imports.FixAttr)
		assert.False(t, ok, "an unresolved name is not something a rewrite clears")
	}
}

func TestTheFormattedFixturePasses(t *testing.T) {
	byRule := fixture(t, goldenDir, nil)

	assert.Empty(t, files(byRule[imports.RuleFormat]))
	assert.Empty(t, files(byRule[imports.RuleUnused]))

	assert.Equal(t, []string{"broken/broken.go"}, files(byRule[imports.RuleUnresolved]))
}

func TestPollutionLeavesLocalPackagesAlone(t *testing.T) {
	byRule := fixture(t, goldenDir, func(l *imports.Linter) {
		l.Pollution = imports.Pollution{PerPackage: 1, FileShare: 0.01, Tests: true}
	})

	for _, issue := range byRule[imports.RulePollution] {
		assert.NotContains(t, issue.Symbol, "example.com/imports",
			"a package of the tree was reported as pollution")
	}

	var reported []string
	for _, issue := range byRule[imports.RulePollution] {
		reported = append(reported, issue.Symbol)
		assert.Equal(t, model.SeverityWarn, issue.Severity)
	}
	assert.ElementsMatch(t, []string{"github.com/stretchr/testify", "github.com/goccy/go-yaml"}, reported)
}

func TestPollutionCountsAPackageAndItsTestsTogether(t *testing.T) {
	byRule := fixture(t, goldenDir, nil)

	require.Len(t, byRule[imports.RulePollution], 1)
	assert.Contains(t, byRule[imports.RulePollution][0].Message, "2 of them in client alone")
}

func TestPollutionSkipsTestFilesWhenAsked(t *testing.T) {
	counted := fixture(t, goldenDir, func(l *imports.Linter) {
		l.Pollution = imports.Pollution{PerPackage: 2, Tests: true}
	})
	require.Len(t, counted[imports.RulePollution], 1,
		"client.go and client_test.go are two files of one package reaching testify")

	skipped := fixture(t, goldenDir, func(l *imports.Linter) {
		l.Pollution = imports.Pollution{PerPackage: 2, Tests: false}
	})
	assert.Empty(t, skipped[imports.RulePollution],
		"without the test file only client.go reaches it, which is one place")
}
