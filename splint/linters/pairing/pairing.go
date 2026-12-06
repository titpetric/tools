// Package pairing reports a file with no test beside it. A test with no
// file beside it.
//
// The linter excuses a file without one when a test somewhere in the document
// references every exported symbol it declares: the tests of such a file
// exist; another package holds them, which is a layout and no
// gap. It excuses a package the tree names in .splint.yml as well: a suite
// elsewhere, a fixture among them, covers what the files register.
//
// A test excuses no file: foo_test.go names foo.go. A directory holding
// only the first is a file somebody deleted or renamed, leaving its test
// behind. The exception is a directory that holds test code and no code: a
// package whose name says so, such as fstest. A package under tests/,
// the place a tree keeps the black box suites that name no file.
//
// The package ports the gofsck analyzer of the same name onto
// the splint model: the check is the same idea and the reading is different,
// because a document is not a syntax tree.
package pairing

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/refindex"
)

// Name selects the linter and labels its issues.
const Name = "pairing"

// The rules this linter reports under.
const (
	// RuleUnpaired is a file with no test named after it.
	RuleUnpaired = "unpaired"

	// RuleOrphan is a test with no file named after it.
	RuleOrphan = "orphan"
)

// Linter reports a file with no test beside it. A package and its test package
// arrive as two definitions of one directory. It gathers the files by
// directory before it pairs any.
type Linter struct {
	// Tag is the build tag guarding the integration tests. A test behind it
	// counts like any other: the file it tests has its test.
	Tag string

	// Allow are the packages the tree excuses by path: an entry covers the
	// path it names and everything below it, matched against the import path
	// and the directory.
	Allow []string
}

// New returns the linter, reading the tests behind the integration tag.
func New() *Linter {
	return &Linter{Tag: "integration"}
}

// Name selects the linter on a --linters list and labels its issues.
func (l *Linter) Name() string {
	return Name
}

// Lint pairs every file with the test named after it.
func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	root = root.WithTagged(l.Tag)

	var (
		results Results
		groups  = map[string]*group{}
		order   []string
	)

	for _, def := range root.Packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		key := def.Package.Path
		if key == "" {
			key = def.Package.ImportPath
		}

		found, known := groups[key]
		if !known {
			found = newGroup(l.Tag)
			groups[key] = found
			order = append(order, key)
		}
		found.read(def)
	}

	index := refindex.Build(root)

	// The linter reports the groups in the order the document named them. A run
	// over the same tree reports the same issues in the same order.
	for _, key := range order {
		groups[key].report(index, &results, l.Allow)
	}

	return results, nil
}

// group is the files of one directory, across all the definitions they arrived
// in, split into the half a test binary compiles and the half it does not.
type group struct {
	// tag names the integration tests: foo_integration_test.go pairs foo.go
	// the way foo_test.go does: a file has a unit test, an integration
	// test, or both.
	tag string

	pkg    model.Package
	named  bool
	files  map[string]model.File
	tested map[string]model.File

	// bases names every file of the directory a test can take its name from,
	// generated files included: the linter does not judge a generated file. A test
	// written beside one still names a file that is there.
	bases map[string]bool

	// symbols are the exported declarations of each file, keyed the way the
	// files are, which lets the report check a standalone file for tests elsewhere.
	symbols map[string][]refindex.Key
}

// newGroup returns an empty group, ready to fill, pairing the integration
// tests behind a tag by the name of the file they test.
func newGroup(tag string) *group {
	return &group{
		tag:     tag,
		files:   map[string]model.File{},
		tested:  map[string]model.File{},
		bases:   map[string]bool{},
		symbols: map[string][]refindex.Key{},
	}
}

// read takes the files of one definition into the group.
//
// The definition that is not the test package names the directory the way an
// importer would. The group takes its name from that one: the test half
// of "x" is "x_test", an import path nothing outside the
// test binary has.
func (g *group) read(def *model.Definition) {
	if !g.named || (g.pkg.TestPackage && !def.Package.TestPackage) {
		g.pkg = def.Package
		g.named = true
	}

	for _, file := range def.Files {
		if !file.Test {
			g.bases[file.Base()] = true
		}
		if file.Generated || packageDoc(def, file) {
			continue
		}
		if file.Test {
			g.tested[g.testBase(file)] = file
			continue
		}
		g.files[file.Base()] = file
	}

	// The exported declarations of every non-test file, recorded against the
	// same key as the file, which lets report check whether a test somewhere else
	// covers the file's whole surface.
	for _, decl := range def.Order() {
		if decl.IsTestScope() || !decl.IsExported() {
			continue
		}
		if file, known := def.Files.Find(decl.File); known && file.Generated {
			continue
		}
		base := strings.TrimSuffix(decl.File, ".go")
		g.symbols[base] = append(g.symbols[base], refindex.Key{
			ImportPath: def.Package.ImportPath,
			Symbol:     decl.Symbol(),
		})
	}
}

// packageDoc reports a doc.go declaring nothing, which holds the
// package's prose and no code to test.
func packageDoc(def *model.Definition, file model.File) bool {
	if file.Test || (file.Name != "doc.go" && file.Name != "docs.go") {
		return false
	}
	for _, decls := range []model.DeclarationList{def.Types, def.Funcs, def.Consts, def.Vars} {
		for _, decl := range decls {
			if decl.File == file.Name {
				return false
			}
		}
	}
	return true
}

// testBase is the name of the file a test file pairs: foo for foo_test.go
// and for foo_integration_test.go alike.
func (g *group) testBase(file model.File) string {
	base := file.Base()
	if g.tag == "" {
		return base
	}
	if trimmed := strings.TrimSuffix(base, "_"+g.tag); trimmed != base && trimmed != "" {
		return trimmed
	}
	return base
}

// report counts the group and reports both halves of the pairing.
//
// The linter counts, and does not report, a standalone file whose exported symbols
// tests reference in full: its tests exist, in the package their authors
// chose. A file exporting no symbol has no surface to excuse it. The linter
// reports it as before.
func (g *group) report(index *refindex.Index, results *Results, allow []string) {
	metric := results.count(g.pkg, len(g.files), len(g.tested))

	if g.exempt(allow) {
		return
	}

	paired := 0
	var standalone []string
	for base := range g.files {
		if _, known := g.tested[base]; known {
			paired++
			continue
		}
		standalone = append(standalone, base)
	}

	var orphans []string
	for base := range g.tested {
		if !g.bases[base] {
			orphans = append(orphans, base)
		}
	}

	// Map iteration has no order. The linter sorts the findings back into the order
	// a reader would list the directory in.
	sort.Strings(standalone)
	sort.Strings(orphans)

	metric.Paired += paired
	metric.StandaloneTests += len(orphans)

	for _, base := range standalone {
		if g.testedElsewhere(index, base) {
			metric.TestedElsewhere++
			continue
		}
		file := g.files[base]
		results.add(metric, Result{
			Rule:     RuleUnpaired,
			Position: position(g.pkg, file),
			Message:  fmt.Sprintf("%s has no %s_test.go beside it", file.Name, base),
		})
	}

	if excused(g.pkg) {
		return
	}

	for _, base := range orphans {
		file := g.tested[base]
		results.addTest(Result{
			Rule:     RuleOrphan,
			Position: position(g.pkg, file),
			Message:  fmt.Sprintf("%s has no %s.go beside it", file.Name, base),
		})
	}
}

// exempt reports a package the tree listed in .splint.yml. An entry covers
// the path it names and everything below it, read against the import path and
// the directory the report prints.
func (g *group) exempt(allow []string) bool {
	for _, prefix := range allow {
		if pathHasPrefix(g.pkg.ImportPath, prefix) || pathHasPrefix(g.pkg.Path, prefix) {
			return true
		}
	}
	return false
}

// pathHasPrefix reports whether path is prefix or a path below it.
func pathHasPrefix(path, prefix string) bool {
	path, prefix = cleanPath(path), cleanPath(prefix)
	if prefix == "" {
		return false
	}
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// cleanPath is a package path as a directory: the dot marking a nested module
// and the separators around a relative path come off.
func cleanPath(path string) string {
	return strings.Trim(strings.TrimPrefix(filepath.ToSlash(path), "."), "/")
}

// excused reports a directory holding test code and no code, the place a test named after nothing belongs: fstest, httptest, testing and a
// repository's own tests each declare a package saying so.
//
// The external test scope of any package takes the name "<name>_test". The
// suffix comes off before the check reads the name: it says where a file compiles,
// not what the directory is for.
//
// A directory says it too. A tree that keeps its black box suites under tests/
// has nothing there for a test to take its name from, by construction: the package
// holds tests and no code: every file there is an orphan and the rule has no
// finding. The check reads the path as segments, never as a prefix, which means
// tests/ at the root and internal/tests/ are both covered. A package merely
// called "attestation" is not.
func excused(pkg model.Package) bool {
	if strings.Contains(strings.TrimSuffix(pkg.Package, "_test"), "test") {
		return true
	}
	return inTestDirectory(pkg.Path) || inTestDirectory(pkg.ImportPath)
}

// inTestDirectory reports a path with a directory named test or tests in it.
func inTestDirectory(path string) bool {
	// A package of a module nested below the root is spelled ".tests" for a
	// module in tests/. The dot marks the nested module and is not part of the
	// directory name.
	path = strings.TrimPrefix(path, ".")
	for _, segment := range strings.Split(filepath.ToSlash(path), "/") {
		switch segment {
		case "test", "tests":
			return true
		}
	}
	return false
}

// testedElsewhere reports a file whose exported symbols are all referenced by
// a test, wherever the test sits.
func (g *group) testedElsewhere(index *refindex.Index, base string) bool {
	keys := g.symbols[base]
	if len(keys) == 0 {
		return false
	}
	for _, key := range keys {
		if !index.TestedDirect(key) {
			return false
		}
	}
	return true
}

// position is where a file is, relative to the root of the parse. The file
// records its base name and the package records the directory. Neither says
// on its own where a reader should look.
func position(pkg model.Package, file model.File) model.Position {
	dir := strings.TrimPrefix(strings.TrimPrefix(pkg.Path, "."), "/")
	name := file.Name
	if dir != "" {
		name = dir + "/" + name
	}
	return model.Position{Package: pkg.Package, File: name}
}
