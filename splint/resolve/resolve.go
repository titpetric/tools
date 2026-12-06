package resolve

import (
	"path"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const (
	SourceAlias = "alias"

	SourceLocal = "local"

	SourceTree = "tree"

	SourceModule = "module"

	SourceMoved = "moved"
)

type Result struct {
	Path string

	Source string

	Candidates []string
}

func (r Result) Found() bool {
	return r.Path != ""
}

func (r Result) Ambiguous() bool {
	return r.Path == "" && len(r.Candidates) > 0
}

type Index struct {
	aliases map[string]string

	byParent map[string][]*model.Definition

	byName map[string][]string

	requires map[string][]string

	names map[string]string

	modules []string
}

func (i *Index) Name(importPath string) (string, bool) {
	if name, ok := i.names[importPath]; ok {
		return name, true
	}

	base := model.BaseName(importPath)
	if i.module(importPath) != "" {
		return base, false
	}
	return base, model.IsPackageName(base)
}

func New(root *model.DocumentRoot, aliases map[string]string) *Index {
	index := &Index{
		aliases:  aliases,
		byParent: map[string][]*model.Definition{},
		byName:   map[string][]string{},
		requires: map[string][]string{},
		names:    map[string]string{},
	}

	if root == nil {
		return index
	}

	for _, def := range root.Packages {
		if def.TestPackage {
			continue
		}
		if def.Package.ImportPath == "" {
			continue
		}
		parent := path.Dir(clean(def.Package.Path))
		index.byParent[parent] = append(index.byParent[parent], def)
		index.names[def.Package.ImportPath] = def.Package.Package

		for _, file := range def.Files {
			for _, spec := range file.ImportDecls.Specs() {
				if spec.Path == "C" {
					continue
				}
				index.addName(spec.Ref(), spec.Path)
			}
		}
	}

	for _, module := range root.Modules {
		if module.Path != "" {
			index.modules = append(index.modules, module.Path)
		}
		for _, require := range module.Requires {
			index.addRequire(require.Path)
		}
	}

	return index
}

func (i *Index) addName(name, importPath string) {
	if name == "" || importPath == "" {
		return
	}
	for _, known := range i.byName[name] {
		if known == importPath {
			return
		}
	}
	i.byName[name] = append(i.byName[name], importPath)
}

func (i *Index) addRequire(modulePath string) {
	name := model.BaseName(modulePath)
	if name == "" {
		return
	}
	for _, known := range i.requires[name] {
		if known == modulePath {
			return
		}
	}
	i.requires[name] = append(i.requires[name], modulePath)
}

func (i *Index) Lookup(def *model.Definition, name string) Result {
	if name == "" {
		return Result{}
	}

	if importPath, ok := i.aliases[name]; ok {
		return Result{Path: importPath, Source: SourceAlias}
	}

	if found := i.local(def, name); found != "" {
		return Result{Path: found, Source: SourceLocal}
	}

	if paths := i.byName[name]; len(paths) == 1 {
		return Result{Path: paths[0], Source: SourceTree}
	} else if len(paths) > 1 {
		return Result{Candidates: sorted(paths)}
	}

	if paths := i.requires[name]; len(paths) == 1 {
		return Result{Path: paths[0], Source: SourceModule}
	} else if len(paths) > 1 {
		return Result{Candidates: sorted(paths)}
	}

	return Result{}
}

func (i *Index) Moved(spec model.ImportSpec) Result {
	if spec.Blank() || spec.Dot() {
		return Result{}
	}
	if _, ok := i.names[spec.Path]; ok {
		return Result{}
	}
	if unread(spec.Path) {
		return Result{}
	}

	module := i.module(spec.Path)
	if module == "" {
		return Result{}
	}

	segments := strings.Split(strings.TrimPrefix(spec.Path, module+"/"), "/")
	for at := 0; at < len(segments); at++ {
		if result := answered(i.under(module, "/"+path.Join(segments[at:]...), spec)); result.Path != "" || result.Ambiguous() {
			return result
		}
	}

	return answered(i.called(module, model.BaseName(spec.Path)))
}

func answered(found []string) Result {
	switch len(found) {
	case 0:
		return Result{}
	case 1:
		return Result{Path: found[0], Source: SourceMoved}
	default:
		return Result{Candidates: sorted(found)}
	}
}

func (i *Index) called(module, name string) []string {
	if !model.IsPackageName(name) {
		return nil
	}

	var found []string
	for importPath, clause := range i.names {
		if clause != name || !strings.HasPrefix(importPath, module+"/") || unread(importPath) {
			continue
		}
		found = append(found, importPath)
	}
	return found
}

func (i *Index) module(importPath string) string {
	out := ""
	for _, module := range i.modules {
		if strings.HasPrefix(importPath, module+"/") && len(module) > len(out) {
			out = module
		}
	}
	if out == "" {
		return ""
	}

	for _, paths := range i.requires {
		for _, required := range paths {
			if strings.HasPrefix(importPath, required+"/") {
				return ""
			}
		}
	}

	return out
}

func unread(importPath string) bool {
	for _, segment := range strings.Split(importPath, "/") {
		if segment == "testdata" || strings.HasPrefix(segment, "_") || strings.HasPrefix(segment, ".") {
			return true
		}
	}
	return false
}

func (i *Index) under(module, tail string, spec model.ImportSpec) []string {
	var found []string
	for importPath, name := range i.names {
		if !strings.HasPrefix(importPath, module+"/") || !strings.HasSuffix(importPath, tail) {
			continue
		}
		if unread(importPath) {
			continue
		}
		if spec.Name == "" && name != model.BaseName(spec.Path) {
			continue
		}
		found = append(found, importPath)
	}
	return found
}

func (i *Index) local(def *model.Definition, name string) string {
	if def == nil {
		return ""
	}

	module := ""
	if def.Module != nil {
		module = def.Module.Path
	}

	for dir := clean(def.Package.Path); ; dir = path.Dir(dir) {
		for _, candidate := range i.byParent[dir] {
			if candidate.Package.Package != name {
				continue
			}
			if candidate == def {
				continue
			}
			if module != "" && (candidate.Module == nil || candidate.Module.Path != module) {
				continue
			}
			return candidate.Package.ImportPath
		}

		if dir == "." || dir == "/" || dir == "" {
			return ""
		}
	}
}

func clean(dir string) string {
	dir = strings.TrimPrefix(dir, "./")
	if dir == "" || dir == "." {
		return "."
	}
	return path.Clean(dir)
}

func sorted(paths []string) []string {
	out := make([]string, len(paths))
	copy(out, paths)
	sort.Strings(out)
	return out
}
