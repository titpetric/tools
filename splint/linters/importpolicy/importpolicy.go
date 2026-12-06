package importpolicy

import (
	"context"
	"fmt"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const Name = "importpolicy"

const RuleDenied = "denied"

type Deny struct {
	Prefix string

	Replacement string
}

var DefaultDenyList = []Deny{
	{Prefix: "gopkg.in/yaml.v2", Replacement: "github.com/goccy/go-yaml"},
	{Prefix: "gopkg.in/yaml.v3", Replacement: "github.com/goccy/go-yaml"},
	{Prefix: "gopkg.in/check.v1", Replacement: "github.com/stretchr/testify"},
	{Prefix: "gopkg.in"},
}

type Linter struct {
	AllowList []string

	DenyList []Deny
}

func New() *Linter {
	return &Linter{DenyList: append([]Deny(nil), DefaultDenyList...)}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	var results Results

	for _, def := range root.Packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		for _, file := range def.Imports.Keys() {
			for _, literal := range def.Imports[file] {
				path := importPath(literal)
				deny, denied := l.denied(path)
				if !denied {
					continue
				}

				results.add(Result{
					Rule:        RuleDenied,
					Symbol:      path,
					Position:    model.Position{Package: def.Package.Package, File: filePath(def.Package, file)},
					Replacement: deny.Replacement,
					Message:     message(path, deny.Replacement),
				})
			}
		}
	}

	return results, nil
}

func (l *Linter) denied(path string) (Deny, bool) {
	for _, prefix := range l.AllowList {
		if covers(prefix, path) {
			return Deny{}, false
		}
	}
	for _, deny := range l.DenyList {
		if covers(deny.Prefix, path) {
			return deny, true
		}
	}
	return Deny{}, false
}

func covers(prefix, path string) bool {
	prefix = strings.TrimSuffix(prefix, "/")
	if prefix == "" {
		return false
	}
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

func message(path, replacement string) string {
	if replacement != "" {
		return fmt.Sprintf("%s is on the deny list: import %s instead", path, replacement)
	}
	return fmt.Sprintf("%s is on the deny list, which names no replacement for it: depend on the module where its repository serves it", path)
}

func importPath(literal string) string {
	if at := strings.LastIndex(literal, " "); at >= 0 {
		literal = literal[at+1:]
	}
	return strings.Trim(literal, `"`)
}

func filePath(pkg model.Package, file string) string {
	dir := strings.TrimPrefix(strings.TrimPrefix(pkg.Path, "."), "/")
	if dir == "" {
		return file
	}
	return dir + "/" + file
}
