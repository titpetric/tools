package modcheck_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/titpetric/tools/splint/linters/modcheck"
	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/modproxy"
)

func lint(t *testing.T, root *model.DocumentRoot) model.LintReport {
	t.Helper()

	report, err := (&modcheck.Linter{}).Lint(context.Background(), root)
	if err != nil {
		t.Fatalf("Lint() error = %v", err)
	}
	return report
}

func rules(report model.LintReport) map[string]int {
	out := map[string]int{}
	for issue := range report.All() {
		out[issue.Rule]++
	}
	return out
}

func document() *model.DocumentRoot {
	return &model.DocumentRoot{
		Modules: []*model.Module{{
			Path: "example.com/main",
			Requires: []model.Require{
				{Path: "example.com/deep", Version: "v1.0.0"},
				{Path: "example.com/thin", Version: "v0.2.0"},
				{Path: "example.com/unused", Version: "v0.1.0"},
				{Path: "example.com/hidden", Version: "v3.0.0", Indirect: true},
			},
		}},
		Packages: model.DefinitionList{
			{
				Package: model.Package{Package: "a", ImportPath: "example.com/main/a", Path: "./a"},
				Imports: model.StringSet{
					"a.go": {`"example.com/deep"`, `"example.com/thin"`},
				},
				Funcs: model.DeclarationList{{
					Kind: model.FuncKind, Name: "Do", File: "a.go",
					References: model.StringSet{
						"deep": {"One", "Two", "Three"},
						"thin": {"Only"},
					},
				}},
			},
			{
				Package: model.Package{Package: "b", ImportPath: "example.com/main/b", Path: "./b"},
				Imports: model.StringSet{"b.go": {`"example.com/deep"`}},
				Funcs: model.DeclarationList{{
					Kind: model.FuncKind, Name: "Go", File: "b.go",
					References: model.StringSet{"deep": {"Four"}},
				}},
			},
		},
	}
}

func TestLinter_Lint(t *testing.T) {
	metrics := lint(t, document()).Metrics()

	deep, ok := metrics.Packages["example.com/deep"].(modcheck.Dependency)
	if !ok {
		t.Fatalf("metrics hold %v", metrics.PackageKeys())
	}
	if deep.Files != 2 || deep.Packages != 2 || deep.Symbols != 4 {
		t.Errorf("deep = %d files, %d pkgs, %d symbols, want 2, 2, 4", deep.Files, deep.Packages, deep.Symbols)
	}
	if deep.Kind() != "direct" || !deep.Shipped() {
		t.Errorf("deep reads %q, shipped %v", deep.Kind(), deep.Shipped())
	}

	unused := metrics.Packages["example.com/unused"].(modcheck.Dependency)
	if unused.Files != 0 || unused.Kind() != "unused" {
		t.Errorf("unused = %d files, %q", unused.Files, unused.Kind())
	}
	if unused.Shipped() {
		t.Error("a dependency nothing imports is not linked by a consumer")
	}
}

func TestLinter_LintRules(t *testing.T) {
	got := rules(lint(t, document()))

	if got[modcheck.RuleUnused] != 1 {
		t.Errorf("unused = %d, want 1: %v", got[modcheck.RuleUnused], got)
	}
	if got[modcheck.RuleThin] != 1 {
		t.Errorf("thin = %d, want 1: %v", got[modcheck.RuleThin], got)
	}
	if got[modcheck.RuleReplace] != 0 || got[modcheck.RuleMajors] != 0 {
		t.Errorf("reported a replace or a major split that is not there: %v", got)
	}
}

func TestLinter_LintReplace(t *testing.T) {
	root := document()
	root.Modules[0].Replaces = []model.Replace{{Path: "example.com/deep", NewPath: "../deep"}}

	report := lint(t, root)
	if got := rules(report)[modcheck.RuleReplace]; got != 1 {
		t.Fatalf("replace = %d, want 1", got)
	}

	for issue := range report.All() {
		if issue.Rule != modcheck.RuleReplace {
			continue
		}
		if issue.Severity != model.SeverityError {
			t.Errorf("a replace reports at %v, want error: a run has to fail on it", issue.Severity)
		}
		if issue.Position.Ref() != "go.mod" {
			t.Errorf("position = %q", issue.Position.Ref())
		}
		if !strings.Contains(issue.Message, "../deep") {
			t.Errorf("message does not say what it resolves to: %q", issue.Message)
		}
	}

	deep := report.Metrics().Packages["example.com/deep"].(modcheck.Dependency)
	if deep.Kind() != "replaced" {
		t.Errorf("deep reads %q, want replaced", deep.Kind())
	}
}

func TestLinter_LintMajors(t *testing.T) {
	root := document()
	root.Modules[0].Requires = append(root.Modules[0].Requires,
		model.Require{Path: "example.com/deep/v2", Version: "v2.0.0"})

	if got := rules(lint(t, root))[modcheck.RuleMajors]; got != 1 {
		t.Errorf("majors = %d, want 1", got)
	}
}

func TestLinter_LintTestOnly(t *testing.T) {
	root := &model.DocumentRoot{
		Modules: []*model.Module{{
			Path:     "example.com/main",
			Requires: []model.Require{{Path: "example.com/testing", Version: "v1.0.0"}},
		}},
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "a_test", ImportPath: "example.com/main/a_test", Path: "./a", TestPackage: true},
			Imports: model.StringSet{"a_test.go": {`"example.com/testing"`}},
		}},
	}

	dep := lint(t, root).Metrics().Packages["example.com/testing"].(modcheck.Dependency)
	if dep.Kind() != "test only" {
		t.Errorf("kind = %q, want test only", dep.Kind())
	}
	if dep.Shipped() {
		t.Error("a test only dependency is not linked by a consumer")
	}
}

func TestLinter_LintDriverImport(t *testing.T) {
	root := &model.DocumentRoot{
		Modules: []*model.Module{{
			Path:     "example.com/main",
			Requires: []model.Require{{Path: "example.com/driver", Version: "v1.0.0"}},
		}},
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "a", ImportPath: "example.com/main/a", Path: "./a"},
			Imports: model.StringSet{"a.go": {`"example.com/driver"`}},
		}},
	}

	if got := rules(lint(t, root))[modcheck.RuleThin]; got != 0 {
		t.Errorf("thin = %d, want 0 for an import that reaches no symbol", got)
	}
}

func TestLinter_LintBlankImportIsNotThin(t *testing.T) {
	root := &model.DocumentRoot{
		Modules: []*model.Module{{
			Path:     "example.com/main",
			Requires: []model.Require{{Path: "example.com/driver", Version: "v1.0.0"}},
		}},
		Packages: model.DefinitionList{{
			Package: model.Package{Package: "main", ImportPath: "example.com/main", Path: "."},
			Imports: model.StringSet{
				"main.go": {`_ "example.com/driver"`},
				"open.go": {`"example.com/driver"`},
			},
			Funcs: model.DeclarationList{{
				Kind: model.FuncKind, Name: "Open", File: "open.go",
				References: model.StringSet{"driver": {"Error"}},
			}},
		}},
	}

	if got := rules(lint(t, root))[modcheck.RuleThin]; got != 0 {
		t.Errorf("thin = %d, want 0 for a dependency imported for its side effect", got)
	}
}

func blanked() *model.DocumentRoot {
	return &model.DocumentRoot{
		Modules: []*model.Module{{
			Path:     "example.com/main",
			Requires: []model.Require{{Path: "example.com/driver", Version: "v1.0.0"}},
		}},
		Packages: model.DefinitionList{
			{
				Package: model.Package{Package: "main", ImportPath: "example.com/main", Path: "."},
				Imports: model.StringSet{
					"main.go":  {`_ "example.com/driver"`},
					"serve.go": {`_ "example.com/driver"`},
				},
			},
			{
				Package: model.Package{Package: "a_test", ImportPath: "example.com/main/a_test", Path: "./a", TestPackage: true},
				Imports: model.StringSet{
					"manager_test.go": {`_ "example.com/driver"`},
				},
			},
			{
				Package: model.Package{Package: "a", ImportPath: "example.com/main/a", Path: "./a"},
				Imports: model.StringSet{
					"a.go": {
						`_ "example.com/driver"`,
						`_ "example.com/main/registry"`,
						`_ "embed"`,
						`"fmt"`,
					},
				},
			},
		},
	}
}

func TestLinter_LintBlank(t *testing.T) {
	report := lint(t, blanked())

	if got := rules(report)[modcheck.RuleBlank]; got != 1 {
		t.Fatalf("blank = %d, want 1: only the library file is reported", got)
	}

	for issue := range report.All() {
		if issue.Rule != modcheck.RuleBlank {
			continue
		}
		if issue.Severity != model.SeverityWarn {
			t.Errorf("a blank import reports at %v, want warn", issue.Severity)
		}
		if issue.Position.Ref() != "a/a.go" {
			t.Errorf("position = %q, want a/a.go", issue.Position.Ref())
		}
		if issue.Symbol != "example.com/driver" {
			t.Errorf("symbol = %q", issue.Symbol)
		}
	}
}

func TestLinter_LintBlankNestedModule(t *testing.T) {
	root := &model.DocumentRoot{
		Modules: []*model.Module{
			{
				Path:     "example.com/main",
				Requires: []model.Require{{Path: "example.com/driver", Version: "v1.0.0"}},
			},
			{
				Path:     "example.com/main/tests",
				Requires: []model.Require{{Path: "example.com/driver", Version: "v1.0.0"}},
			},
		},
		Packages: model.DefinitionList{
			{
				Package: model.Package{Package: "tests", ImportPath: "example.com/main/tests", Path: ".tests"},
				Imports: model.StringSet{"helper.go": {`_ "example.com/driver"`}},
			},
			{
				Package: model.Package{Package: "suite", ImportPath: "example.com/main/tests/suite", Path: ".tests/suite"},
				Imports: model.StringSet{"suite.go": {`_ "example.com/driver"`}},
			},
		},
	}

	want := map[string]bool{"tests/helper.go": false, "tests/suite/suite.go": false}
	for issue := range lint(t, root).All() {
		if issue.Rule != modcheck.RuleBlank {
			continue
		}
		if _, known := want[issue.Position.Ref()]; !known {
			t.Errorf("position = %q, want a path under tests/", issue.Position.Ref())
			continue
		}
		want[issue.Position.Ref()] = true
	}
	for path, found := range want {
		if !found {
			t.Errorf("no blank finding at %q", path)
		}
	}
}

func fakeProxy(t *testing.T) *modproxy.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodHead:
			w.Header().Set("Content-Length", "1000")
			w.WriteHeader(http.StatusOK)

		case strings.HasSuffix(r.URL.Path, ".mod"):
			if strings.Contains(r.URL.Path, "/deep/") {
				fmt.Fprint(w, "module example.com/deep\n\nrequire example.com/thin v0.2.0\n")
				return
			}
			fmt.Fprint(w, "module example.com/other\n")

		default:
			json.NewEncoder(w).Encode(map[string]any{"Version": "v1.0.0"})
		}
	}))
	t.Cleanup(server.Close)

	return &modproxy.Client{Proxy: server.URL, HTTP: server.Client(), Sizes: modproxy.OpenCache("")}
}

func TestLinter_LintReach(t *testing.T) {
	linter := &modcheck.Linter{Proxy: fakeProxy(t)}

	report, err := linter.Lint(context.Background(), document())
	if err != nil {
		t.Fatalf("Lint() error = %v", err)
	}
	metrics := report.Metrics()

	deep := metrics.Packages["example.com/deep"].(modcheck.Dependency)
	if deep.Size != 1000 {
		t.Fatalf("deep = %d bytes, want the Content-Length of the zip", deep.Size)
	}
	if deep.Reach != 1 || deep.Weight != 2000 {
		t.Errorf("deep reaches %d modules weighing %d, want 1 and 2000", deep.Reach, deep.Weight)
	}

	thin := metrics.Packages["example.com/thin"].(modcheck.Dependency)
	if thin.Reach != 0 || thin.Weight != 1000 {
		t.Errorf("thin reaches %d modules weighing %d, want 0 and 1000", thin.Reach, thin.Weight)
	}
}

func TestLinter_Statistics(t *testing.T) {
	stats := lint(t, document()).Statistics()
	if len(stats) != 1 {
		t.Fatalf("Statistics() = %d tables, want 1", len(stats))
	}

	table := stats[0]
	if table.Header == "" || table.Footer == "" {
		t.Errorf("table reads header %q and footer %q, want both", table.Header, table.Footer)
	}
	if len(table.Labels) != 10 || len(table.Rows) != 4 {
		t.Fatalf("Labels = %v, Rows = %d", table.Labels, len(table.Rows))
	}
	for _, row := range table.Rows {
		if row[2] != "-" {
			t.Errorf("size = %q with no proxy, want %q", row[2], "-")
		}
	}
	if !strings.Contains(table.Footer, "4 dependencies") {
		t.Errorf("footer = %q", table.Footer)
	}
}

func TestLinter_Name(t *testing.T) {
	if got := modcheck.New().Name(); got != modcheck.Name {
		t.Errorf("Name() = %q", got)
	}
}
