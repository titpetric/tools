package tests_test

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/parsers/analyzer"
	"github.com/titpetric/tools/splint/parsers/simpleparser"
	"github.com/titpetric/tools/splint/pkg/splint"
	"github.com/titpetric/tools/splint/tests"
)

var workspace = envOr("SPLINT_WORKSPACE", "/root/workspace/github")

var projects = []string{
	"atkins", "cli", "etl", "exp", "go-web-crontab", "lessgo", "mig", "oida",
	"pdo", "phpscript", "platform", "platform-app", "secretsmanager", "tools",
	"vuego", "vuego-cli",
}

const budget = 0.001

var allowed = map[string]string{
	"Complexity.Cognitive": "gocognit weights a branch by how deeply it nests in the syntax tree, which a line scan has none of",
	"Complexity.Cyclomatic": "gocyclo counts the branch nodes of a tree, and a line scan counts the keywords " +
		"that produce them, which part company inside a composite literal",
}

func explained(path string) (string, bool) {
	for suffix, note := range allowed {
		if path == suffix || strings.HasSuffix(path, "."+suffix) {
			return note, true
		}
	}
	return "", false
}

func TestParity(t *testing.T) {
	harness(t)

	totals := map[string]int{}
	examples := map[string]string{}
	var compared, differing int

	for _, project := range projects {
		root := filepath.Join(workspace, project)
		if _, err := os.Stat(root); err != nil {
			t.Logf("skipping %s, not checked out", project)
			continue
		}

		t.Run(project, func(t *testing.T) {
			out := compare(t, root)
			for path, count := range out.counts {
				totals[path] += count
				if _, seen := examples[path]; !seen {
					examples[path] = out.examples[path]
				}
			}
			compared += out.compared
			differing += out.differing
		})
	}

	if compared == 0 {
		t.Skip("no project was read")
	}

	t.Logf("total: %d values compared, %d differ (%.4f%%)", compared, differing, percent(differing, compared))

	unexplained := 0
	for _, path := range sortedKeys(totals) {
		note, ok := explained(path)
		if !ok {
			note = "unexplained"
			unexplained += totals[path]
		}
		t.Logf("  %-30s %7d  %s", path, totals[path], note)
		if !ok && examples[path] != "" {
			t.Logf("      %s", examples[path])
		}
	}

	share := float64(unexplained) / float64(compared)
	t.Logf("unexplained: %d of %d values, %.4f%%, budget %.4f%%",
		unexplained, compared, share*100, budget*100)
	if share > budget {
		t.Errorf("the parsers differ on %.4f%% of values, over the budget of %.4f%%", share*100, budget*100)
	}
}

type result struct {
	counts    map[string]int
	examples  map[string]string
	compared  int
	differing int
}

func (r result) note(path, example string) {
	if _, seen := r.examples[path]; !seen {
		r.examples[path] = example
	}
}

func compare(t *testing.T, root string) result {
	t.Helper()

	options := splint.Options{SourcePath: root, Pattern: "./...", IncludeSources: true}

	reference, err := analyzer.New(options).Parse(context.Background())
	if err != nil {
		t.Skipf("the ast parser could not read %s: %v", root, err)
	}

	parsed, err := simpleparser.New(options).Parse(context.Background())
	if err != nil {
		t.Fatalf("the simple parser could not read %s: %v", root, err)
	}

	left, right := index(reference), index(parsed)
	out := result{counts: map[string]int{}, examples: map[string]string{}}

	for _, key := range union(left, right) {
		a, inLeft := left[key]
		b, inRight := right[key]

		switch {
		case !inRight:
			out.counts["_onlyInAst"]++
			out.differing++
			out.note("_onlyInAst", key)
			continue
		case !inLeft:
			out.counts["_onlyInSimple"]++
			out.differing++
			out.note("_onlyInSimple", key)
			continue
		}

		out.compared += values(a)
		for _, difference := range tests.Diff(tests.Canonical(a), tests.Canonical(b), normalise) {
			path := tests.Field(difference.Path)
			out.counts[path]++
			out.differing++
			out.note(path, key+" "+difference.String())
		}
	}

	t.Logf("%d packages, %d values compared, %d differ (%.4f%%)",
		len(left), out.compared, out.differing, percent(out.differing, out.compared))
	for _, path := range sortedKeys(out.counts) {
		note, ok := explained(path)
		if !ok {
			note = "unexplained"
		}
		t.Logf("  %-30s %7d  %s", path, out.counts[path], note)
		if !ok {
			t.Logf("      %s", out.examples[path])
		}
	}

	return out
}

func index(doc *model.DocumentRoot) map[string]*model.Definition {
	out := map[string]*model.Definition{}

	for _, def := range doc.Packages {
		key := def.Package.Path + "|" + def.Package.ImportPath
		if def.Package.TestPackage {
			key += "|test"
		}
		out[key] = def
	}

	return out
}

func normalise(path string, a, b any) (any, any) {
	if strings.HasSuffix(path, "Source") {
		return alignment(a), alignment(b)
	}

	if strings.HasSuffix(path, ".References") {
		return nil, nil
	}

	if strings.HasSuffix(path, ".Type") {
		return flatten(a), flatten(b)
	}

	if strings.HasSuffix(path, ".Globals") {
		return nil, nil
	}

	return a, b
}

func flatten(value any) any {
	text, ok := value.(string)
	if !ok {
		return value
	}
	return collapse(strings.NewReplacer("\n", " ", "\r", " ").Replace(text))
}

func alignment(value any) any {
	source, ok := value.(string)
	if !ok {
		return value
	}

	lines := strings.Split(source, "\n")
	for i, line := range lines {
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		lines[i] = line[:indent] + collapse(line[indent:])
	}
	return strings.Join(lines, "\n")
}

func collapse(text string) string {
	var out strings.Builder
	space := false

	for i := 0; i < len(text); i++ {
		if text[i] == ' ' || text[i] == '\t' {
			space = true
			continue
		}
		if space {
			out.WriteByte(' ')
			space = false
		}
		out.WriteByte(text[i])
	}

	return out.String()
}

func values(def *model.Definition) int {
	return tests.Scalars(tests.Canonical(def))
}

func union(left, right map[string]*model.Definition) []string {
	seen := map[string]bool{}
	var keys []string

	for _, side := range []map[string]*model.Definition{left, right} {
		for key := range side {
			if !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}

	sort.Strings(keys)
	return keys
}

func sortedKeys(counts map[string]int) []string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func percent(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole) * 100
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
