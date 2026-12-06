package pairing_test

import (
	"context"
	"strings"
	"testing"

	"github.com/titpetric/tools/splint/linters/pairing"
	"github.com/titpetric/tools/splint/model"
)

// document wraps a set of definitions into the document a linter reads.
func document(defs ...*model.Definition) *model.DocumentRoot {
	return &model.DocumentRoot{Packages: model.DefinitionList(defs)}
}

// definition is one package of a document, files and nothing else: the linter
// reads the file list and never looks at a declaration.
func definition(pkg model.Package, files ...model.File) *model.Definition {
	return &model.Definition{Package: pkg, Files: model.FileList(files)}
}

// lint runs the linter and returns what it reported.
func lint(t *testing.T, root *model.DocumentRoot) ([]model.Issue, model.LintReport) {
	t.Helper()

	report, err := pairing.New().Lint(context.Background(), root)
	if err != nil {
		t.Fatalf("Lint() error = %v", err)
	}
	if report.Linter() != pairing.Name {
		t.Errorf("Linter() = %q, want %q", report.Linter(), pairing.Name)
	}

	issues := model.Issues(report)
	if len(issues) != report.Len() {
		t.Errorf("Len() = %d, walked %d", report.Len(), len(issues))
	}
	return issues, report
}

// metric returns what the report counted against one import path.
func metric(t *testing.T, report model.LintReport, path string) pairing.Metric {
	t.Helper()

	value, known := report.Metrics().Packages[path]
	if !known {
		t.Fatalf("no metric for %q, have %v", path, report.Metrics().PackageKeys())
	}
	found, ok := value.(pairing.Metric)
	if !ok {
		t.Fatalf("metric for %q is %T", path, value)
	}
	return found
}

// TestLinter_Lint covers the shape the fixture arrives in: a package and its
// tests as two definitions of the same directory, one file paired and one not.
func TestLinter_Lint(t *testing.T) {
	root := document(
		definition(
			model.Package{Package: "paired", ImportPath: "example.com/fixture/paired", Path: "./paired"},
			model.File{Name: "paired.go"},
			model.File{Name: "lonely.go"},
		),
		definition(
			model.Package{Package: "paired_test", ImportPath: "example.com/fixture/paired_test", Path: "./paired", TestPackage: true},
			model.File{Name: "paired_test.go", Test: true},
		),
	)

	issues, report := lint(t, root)
	if len(issues) != 1 {
		t.Fatalf("reported %d issues, want 1: %#v", len(issues), issues)
	}
	if issues[0].Rule != pairing.RuleUnpaired {
		t.Errorf("rule = %q, want %q", issues[0].Rule, pairing.RuleUnpaired)
	}
	if issues[0].Position.Ref() != "paired/lonely.go" {
		t.Errorf("position = %q, want %q", issues[0].Position.Ref(), "paired/lonely.go")
	}
	if issues[0].Message != "lonely.go has no lonely_test.go beside it" {
		t.Errorf("message = %q", issues[0].Message)
	}

	// The two definitions are one package, counted once and under the import
	// path a consumer would name.
	if keys := report.Metrics().PackageKeys(); len(keys) != 1 {
		t.Fatalf("counted %v, want one package", keys)
	}
	want := pairing.Metric{Files: 2, Tests: 1, Paired: 1, StandaloneFiles: 1}
	if got := metric(t, report, "example.com/fixture/paired"); got != want {
		t.Errorf("metric = %+v, want %+v", got, want)
	}
}

// TestLinter_Lint_Generated covers the files nobody wrote, which are neither
// reported nor counted on either side of the pairing.
func TestLinter_Lint_Generated(t *testing.T) {
	root := document(definition(
		model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
		model.File{Name: "zz_generated.go", Generated: true},
		model.File{Name: "x.go"},
		model.File{Name: "x_test.go", Test: true},
	))

	issues, report := lint(t, root)
	if len(issues) != 0 {
		t.Fatalf("reported %d issues, want none: %#v", len(issues), issues)
	}

	want := pairing.Metric{Files: 1, Tests: 1, Paired: 1}
	if got := metric(t, report, "example.com/x"); got != want {
		t.Errorf("metric = %+v, want %+v", got, want)
	}
}

// TestLinter_Allow covers the packages a tree excuses by path, against its
// import path and its directory: the files stay counted and the linter
// reports none of them.
func TestLinter_Allow(t *testing.T) {
	for _, allow := range []string{"example.com/app/bindings", "bindings"} {
		root := document(
			definition(
				model.Package{Package: "bindings", ImportPath: "example.com/app/bindings", Path: "bindings"},
				model.File{Name: "strings.go"},
				model.File{Name: "path.go"},
			),
			definition(
				model.Package{Package: "other", ImportPath: "example.com/app/other", Path: "other"},
				model.File{Name: "other.go"},
			),
		)

		linter := pairing.New()
		linter.Allow = []string{allow}
		report, err := linter.Lint(context.Background(), root)
		if err != nil {
			t.Fatalf("Lint() error = %v", err)
		}

		issues := model.Issues(report)
		if len(issues) != 1 || issues[0].Position.Ref() != "other/other.go" {
			t.Fatalf("allow %q: reported %#v, want the one outside the allowance", allow, issues)
		}

		want := pairing.Metric{Files: 2}
		if got := metric(t, report, "example.com/app/bindings"); got != want {
			t.Errorf("allow %q: metric = %+v, want %+v", allow, got, want)
		}
	}
}

// TestLinter_AllowNestedModule covers a package below a nested module, whose
// directory the parse spells with a leading dot.
func TestLinter_AllowNestedModule(t *testing.T) {
	root := document(definition(
		model.Package{Package: "runner", ImportPath: "example.com/app/tests/runner", Path: ".tests/runner"},
		model.File{Name: "run.go"},
	))

	linter := pairing.New()
	linter.Allow = []string{"tests/runner"}
	report, err := linter.Lint(context.Background(), root)
	if err != nil {
		t.Fatalf("Lint() error = %v", err)
	}
	if issues := model.Issues(report); len(issues) != 0 {
		t.Fatalf("reported %#v, want the nested module excused", issues)
	}
}

// TestLinter_Lint_GeneratedPair covers a test written for a generated file.
// The linter does not judge the file, yet the file exists. The test beside it pairs.
func TestLinter_Lint_GeneratedPair(t *testing.T) {
	root := document(definition(
		model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
		model.File{Name: "schema_gen.go", Generated: true},
		model.File{Name: "schema_gen_test.go", Test: true},
	))

	issues, report := lint(t, root)
	if len(issues) != 0 {
		t.Fatalf("reported %d issues, want none: %#v", len(issues), issues)
	}

	want := pairing.Metric{Tests: 1}
	if got := metric(t, report, "example.com/x"); got != want {
		t.Errorf("metric = %+v, want %+v", got, want)
	}
}

// TestLinter_Lint_StandaloneTest covers a test naming a file that is not
// there, which is an error: somebody deleted or renamed the file and the test that
// names it stayed behind.
func TestLinter_Lint_StandaloneTest(t *testing.T) {
	root := document(definition(
		model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"},
		model.File{Name: "moved_test.go", Test: true},
	))

	issues, report := lint(t, root)
	if len(issues) != 1 {
		t.Fatalf("reported %d issues, want 1: %#v", len(issues), issues)
	}
	if issues[0].Rule != pairing.RuleOrphan {
		t.Errorf("rule = %q, want %q", issues[0].Rule, pairing.RuleOrphan)
	}
	if issues[0].Severity != model.SeverityError {
		t.Errorf("severity = %v, want %v", issues[0].Severity, model.SeverityError)
	}
	if issues[0].Position.Ref() != "x/moved_test.go" {
		t.Errorf("position = %q, want %q", issues[0].Position.Ref(), "x/moved_test.go")
	}
	if issues[0].Message != "moved_test.go has no moved.go beside it" {
		t.Errorf("message = %q", issues[0].Message)
	}

	want := pairing.Metric{Tests: 1, StandaloneTests: 1}
	if got := metric(t, report, "example.com/x"); got != want {
		t.Errorf("metric = %+v, want %+v", got, want)
	}
}

// TestLinter_Lint_TestPackage covers the exception: a directory declaring a
// package of test code holds tests that are nobody's counterpart. The count
// still records them, because the exception covers what the linter reports.
func TestLinter_Lint_TestPackage(t *testing.T) {
	for _, name := range []string{"fstest", "testing", "httptest", "tests"} {
		root := document(definition(
			model.Package{Package: name, ImportPath: "example.com/" + name, Path: "./" + name},
			model.File{Name: "helpers_test.go", Test: true},
		))

		issues, report := lint(t, root)
		if len(issues) != 0 {
			t.Errorf("package %s reported %d issues, want none: %#v", name, len(issues), issues)
		}

		want := pairing.Metric{Tests: 1, StandaloneTests: 1}
		if got := metric(t, report, "example.com/"+name); got != want {
			t.Errorf("package %s metric = %+v, want %+v", name, got, want)
		}
	}
}

// TestLinter_Lint_ExternalTestPackage covers the name the exception must not
// read. Every package has an external test scope called "<name>_test". The
// suffix says where a file compiles and not what the directory is for, so
// a directory arriving as that half alone is still reported.
func TestLinter_Lint_ExternalTestPackage(t *testing.T) {
	root := document(definition(
		model.Package{Package: "platform_test", ImportPath: "example.com/platform_test", Path: "./platform", TestPackage: true},
		model.File{Name: "orphan_test.go", Test: true, Package: "platform_test"},
	))

	issues, _ := lint(t, root)
	if len(issues) != 1 {
		t.Fatalf("reported %d issues, want 1: %#v", len(issues), issues)
	}
	if issues[0].Rule != pairing.RuleOrphan || issues[0].Severity != model.SeverityError {
		t.Errorf("issue = %+v, want an orphan error", issues[0])
	}
	if issues[0].Position.Ref() != "platform/orphan_test.go" {
		t.Errorf("position = %q, want %q", issues[0].Position.Ref(), "platform/orphan_test.go")
	}
}

// TestLinter_Lint_TestsDirectory covers the directory the exception reads. A
// tree that keeps its black box suites under tests/ has nothing there for a
// test to take its name from. Those files are not orphans; a package whose name
// merely contains the word is not the same thing and is still reported.
func TestLinter_Lint_TestsDirectory(t *testing.T) {
	for name, test := range map[string]struct {
		pkg  model.Package
		want int
	}{
		"tests at the root": {
			pkg:  model.Package{Package: "runner_test", ImportPath: "example.com/tests/runner", Path: "./tests/runner", TestPackage: true},
			want: 0,
		},
		"tests below a package": {
			pkg:  model.Package{Package: "engine_test", ImportPath: "example.com/internal/tests/engine", Path: "./internal/tests/engine", TestPackage: true},
			want: 0,
		},
		"a directory named test": {
			pkg:  model.Package{Package: "vm_test", ImportPath: "example.com/test/vm", Path: "./test/vm", TestPackage: true},
			want: 0,
		},
		"tests of a nested module": {
			pkg:  model.Package{Package: "suite_test", ImportPath: "example.com/fixture/suite", Path: ".tests", TestPackage: true},
			want: 0,
		},
		"a directory whose name merely holds the word": {
			pkg:  model.Package{Package: "audit", ImportPath: "example.com/attestation", Path: "./attestation", TestPackage: false},
			want: 1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := document(definition(test.pkg,
				model.File{Name: "orphan_test.go", Test: true, Package: test.pkg.Package},
			))
			issues, _ := lint(t, root)
			if len(issues) != test.want {
				t.Fatalf("reported %d issues, want %d: %#v", len(issues), test.want, issues)
			}
		})
	}
}

// TestLinter_Lint_Empty covers a document holding nothing, which is a linter
// with no finding to report and no failure.
func TestLinter_Lint_Empty(t *testing.T) {
	issues, report := lint(t, document())
	if len(issues) != 0 {
		t.Errorf("reported %d issues on an empty document", len(issues))
	}
	if !report.Metrics().Empty() {
		t.Errorf("counted %v on an empty document", report.Metrics().PackageKeys())
	}
	for _, table := range report.Statistics() {
		if !table.Empty() {
			t.Errorf("tabled %v on an empty document", table.Rows)
		}
	}
}

// TestLinter_Lint_Cancelled covers the context the framework hands in: a run
// that the caller cancels reports the cancellation and no partial answer.
func TestLinter_Lint_Cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	root := document(definition(model.Package{Package: "x", Path: "./x"}, model.File{Name: "x.go"}))
	if _, err := pairing.New().Lint(ctx, root); err == nil {
		t.Error("Lint() error = nil on a cancelled context")
	}
}

// TestResults_Statistics covers the table and the one line under it.
func TestResults_Statistics(t *testing.T) {
	root := document(
		definition(
			model.Package{Package: "a", ImportPath: "example.com/a", Path: "./a"},
			model.File{Name: "a.go"},
			model.File{Name: "a_test.go", Test: true},
		),
		definition(
			model.Package{Package: "b", ImportPath: "example.com/b", Path: "./b"},
			model.File{Name: "b.go"},
			model.File{Name: "gone_test.go", Test: true},
		),
	)

	_, report := lint(t, root)
	tables := report.Statistics()
	if len(tables) != 1 {
		t.Fatalf("reported %d tables, want 1", len(tables))
	}

	table := tables[0]
	if len(table.Labels) != 7 {
		t.Errorf("labels = %v", table.Labels)
	}
	if len(table.Rows) != 2 {
		t.Fatalf("rows = %v", table.Rows)
	}
	if table.Rows[0][0] != "example.com/a" || table.Rows[1][0] != "example.com/b" {
		t.Errorf("rows are out of order: %v", table.Rows)
	}
	if got := table.Rows[1]; got[3] != "0" || got[4] != "1" || got[5] != "1" {
		t.Errorf("row = %v, want one standalone file and one standalone test", got)
	}

	want := "1 of 2 files have a test beside them across 2 packages, leaving 1 file and 1 test standing alone, with 0 files tested from another package."
	if table.Footer != want {
		t.Errorf("footer = %q, want %q", table.Footer, want)
	}
	if table.Header == "" {
		t.Error("header is empty")
	}
}

// TestLinter_Name covers the name that selects the linter.
func TestLinter_Name(t *testing.T) {
	if got := pairing.New().Name(); got != pairing.Name {
		t.Errorf("Name() = %q, want %q", got, pairing.Name)
	}
}

// elsewhere builds a directory of one file and one exported symbol. A
// test in another package that may or may not reference it.
func elsewhere(referenced string) *model.DocumentRoot {
	subject := definition(
		model.Package{Package: "a", ImportPath: "example.com/a", Path: "./a"},
		model.File{Name: "config.go"},
	)
	subject.Funcs = model.DeclarationList{
		{Kind: model.FuncKind, Name: "Load", File: "config.go", Line: 3},
	}

	test := definition(
		model.Package{Package: "b_test", ImportPath: "example.com/b_test", Path: "./b", TestPackage: true},
		model.File{Name: "b_test.go", Test: true},
	)
	test.Imports = model.StringSet{"b_test.go": []string{`"example.com/a"`}}
	test.Funcs = model.DeclarationList{
		{
			Kind:       model.FuncKind,
			Name:       "TestLoad",
			File:       "b_test.go",
			Line:       1,
			References: model.StringSet{"a": []string{referenced}},
		},
	}

	return document(subject, test)
}

// TestLinter_Lint_TestedElsewhere covers the excuse: a standalone file whose
// exported surface a test in another package references counts
// and stays out of the report. One whose surface no test reaches stays a finding.
func TestLinter_Lint_TestedElsewhere(t *testing.T) {
	issues, report := lint(t, elsewhere("Load"))
	for _, issue := range issues {
		if issue.Position.File == "a/config.go" {
			t.Errorf("config.go is reported although a test references Load: %v", issue)
		}
	}
	if want := "with 1 file tested from another package"; !contains(report, want) {
		t.Errorf("the footer does not say %q", want)
	}

	issues, _ = lint(t, elsewhere("Other"))
	found := false
	for _, issue := range issues {
		if issue.Position.File == "a/config.go" {
			found = true
		}
	}
	if !found {
		t.Error("config.go is not reported although nothing references Load")
	}
}

// contains reports the footer of the one table saying something.
func contains(report model.LintReport, want string) bool {
	for _, table := range report.Statistics() {
		if strings.Contains(table.Footer, want) {
			return true
		}
	}
	return false
}

// TestLinter_Lint_Tagged covers a test file behind the integration tag: it
// pairs the file it names. One behind another constraint does not.
func TestLinter_Lint_Tagged(t *testing.T) {
	pkg := model.Package{Package: "store", ImportPath: "example.com/store", Path: "./store"}
	root := document(definition(pkg, model.File{Name: "store.go"}, model.File{Name: "linux.go"}))
	root.Tagged = model.DefinitionList{{
		Package: model.Package{Package: "store_test", ImportPath: "example.com/store_test", Path: "./store", TestPackage: true},
		Files: model.FileList{
			{Name: "store_test.go", Test: true},
			{Name: "linux_test.go", Test: true},
		},
		Excluded: model.StringSet{"store_test.go": {"integration"}, "linux_test.go": {"linux"}},
	}}

	issues, _ := lint(t, root)
	if len(issues) != 1 || !strings.HasPrefix(issues[0].Message, "linux.go has no") {
		t.Errorf("issues = %v, want linux.go unpaired alone", issues)
	}
}

// TestLinter_Lint_IntegrationName covers a test file named for the
// integration tag: foo_integration_test.go pairs foo.go the way foo_test.go
// does, behind the tag or not, and names no foo_integration.go.
func TestLinter_Lint_IntegrationName(t *testing.T) {
	pkg := model.Package{Package: "store", ImportPath: "example.com/store", Path: "./store"}
	tests := model.Package{Package: "store_test", ImportPath: "example.com/store_test", Path: "./store", TestPackage: true}
	root := document(
		definition(pkg, model.File{Name: "root.go"}, model.File{Name: "store.go"}, model.File{Name: "both.go"}),
		definition(tests, model.File{Name: "store_integration_test.go", Test: true}, model.File{Name: "both_test.go", Test: true}),
	)
	root.Tagged = model.DefinitionList{{
		Package: tests,
		Files: model.FileList{
			{Name: "root_integration_test.go", Test: true},
			{Name: "both_integration_test.go", Test: true},
		},
		Excluded: model.StringSet{"root_integration_test.go": {"integration"}, "both_integration_test.go": {"integration"}},
	}}

	if issues, _ := lint(t, root); len(issues) != 0 {
		t.Errorf("issues = %v, want every file paired", issues)
	}
}

// TestLinter_Lint_PackageDoc covers docs.go holding the package prose: it
// declares nothing. Nothing pairs it, while a docs.go declaring code does.
func TestLinter_Lint_PackageDoc(t *testing.T) {
	pkg := model.Package{Package: "x", ImportPath: "example.com/x", Path: "./x"}

	prose := definition(pkg, model.File{Name: "docs.go"}, model.File{Name: "x.go"}, model.File{Name: "x_test.go", Test: true})
	if issues, _ := lint(t, document(prose)); len(issues) != 0 {
		t.Errorf("reported %#v on a prose docs.go", issues)
	}

	code := definition(pkg, model.File{Name: "docs.go"})
	code.Funcs = model.DeclarationList{{Kind: model.FuncKind, Name: "render", File: "docs.go"}}
	if issues, _ := lint(t, document(code)); len(issues) != 1 {
		t.Errorf("reported %d issues on a docs.go with code, want 1", len(issues))
	}
}
