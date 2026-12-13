// Package checker runs a rule file over a directory tree.
package checker

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"

	"github.com/titpetric/tools/ruleslint/model"
)

// Runner checks a tree: where the tree is, and where a linter writes.
type Runner struct {
	Root string
	Out  io.Writer
}

// Run checks the tree against cfg, and refuses a root that is not a directory.
func (r Runner) Run(cfg *model.Config) (model.Checks, error) {
	info, err := os.Stat(r.Root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s: not a directory", r.Root)
	}

	var checks model.Checks
	for _, dir := range cfg.Dirs {
		checks = append(checks, r.dir(dir)...)
	}
	return append(checks, r.lint(cfg.Linters)...), nil
}

// dir checks every directory a dir block resolves to against its entries.
func (r Runner) dir(block *model.Dir) model.Checks {
	matches := expand(r.Root, ".", block.Pattern, nil)
	var dirs []match
	for _, one := range matches {
		if one.dir {
			dirs = append(dirs, one)
		}
	}

	if len(dirs) == 0 && !block.Optional && !free(block.Pattern, nil) {
		detail := "no such directory"
		if len(matches) > 0 {
			detail = "not a directory"
		}
		return model.Checks{{Line: block.Line, Path: block.Pattern, Rule: "dir " + block.Pattern, Detail: detail}}
	}

	var checks model.Checks
	for _, one := range dirs {
		skip := r.skips(block, one)
		for _, entry := range block.Entries {
			checks = append(checks, r.entry(entry, one, skip)...)
		}
		checks = append(checks, r.unnamed(block, one, skip)...)
	}
	return checks
}

// skips resolves the paths a dir block ignores under parent.
func (r Runner) skips(block *model.Dir, parent match) map[string]bool {
	if len(block.Skips) == 0 {
		return nil
	}
	set := make(map[string]bool)
	for _, skip := range block.Skips {
		for _, one := range expand(r.Root, parent.path, skip.Pattern, parent.binds) {
			set[one.path] = true
		}
	}
	return set
}

// skippedPath reports whether p or a directory above it is in set.
func skippedPath(set map[string]bool, p string) bool {
	for p != "" && p != "." && p != "/" {
		if set[p] {
			return true
		}
		p = path.Dir(p)
	}
	return false
}

// unnamed reports the paths of a directory no entry of its block names.
func (r Runner) unnamed(block *model.Dir, parent match, skip map[string]bool) model.Checks {
	if block.Pattern == "" || block.Rest {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(r.Root, parent.path))
	if err != nil {
		return nil
	}

	named := make(map[string]bool, len(entries))
	for _, entry := range block.Entries {
		for _, one := range step(r.Root, parent, head(entry.Pattern)) {
			named[path.Base(one.path)] = true
		}
	}

	var checks model.Checks
	for _, one := range entries {
		rel := path.Join(parent.path, one.Name())
		if skippedPath(skip, rel) {
			continue
		}
		if !named[one.Name()] {
			checks = append(checks, model.Check{
				Line:   block.Line,
				Path:   rel,
				Rule:   "dir " + block.Pattern,
				Detail: "no rule names it",
			})
		}
	}
	return checks
}

// entry checks one path pattern under a dir block, and the text its matches hold.
func (r Runner) entry(entry *model.Entry, parent match, skip map[string]bool) model.Checks {
	pattern := subst(entry.Pattern, parent.binds)
	matches := expand(r.Root, parent.path, entry.Pattern, parent.binds)
	matches = slices.DeleteFunc(matches, func(one match) bool { return skippedPath(skip, one.path) })

	var checks model.Checks
	if !entry.Optional && !free(entry.Pattern, parent.binds) {
		one := model.Check{Line: entry.Line, Path: parent.path, Rule: pattern, OK: len(matches) > 0}
		if !one.OK {
			one.Detail = "missing " + pattern
		}
		checks = append(checks, one)
	}

	for _, file := range matches {
		for _, rule := range entry.Rules {
			checks = append(checks, r.rule(rule, file))
		}
	}
	return checks
}

// rule reads a matched file and reports whether it holds what require names and holds nothing deny names.
func (r Runner) rule(rule model.Rule, file match) model.Check {
	text := subst(rule.Text, file.binds)
	one := model.Check{Line: rule.Line, Path: file.path, Rule: rule.Key() + " '" + text + "'"}

	if file.dir {
		one.Detail = "is a directory and holds no text"
		return one
	}

	data, err := os.ReadFile(filepath.Join(r.Root, file.path))
	switch found := holds(string(data), text); {
	case err != nil:
		one.Detail = err.Error()
	case rule.Deny && found:
		one.Detail = "holds '" + text + "'"
	case rule.Deny || found:
		one.OK = true
	default:
		one.Detail = "does not hold '" + text + "'"
	}
	return one
}

// lint runs the commands of the linters block, each in the root of the tree.
func (r Runner) lint(linters []model.Linter) model.Checks {
	var checks model.Checks
	for _, linter := range linters {
		cmd := exec.Command("sh", "-c", linter.Command)
		cmd.Dir = r.Root
		cmd.Stdout, cmd.Stderr = r.Out, r.Out

		one := model.Check{Line: linter.Line, Rule: linter.Command}
		if err := cmd.Run(); err != nil {
			one.Detail = linter.Command + ": " + err.Error()
		} else {
			one.OK = true
		}
		checks = append(checks, one)
	}
	return checks
}
