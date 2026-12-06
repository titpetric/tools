package collector

import (
	"go/ast"
	"go/types"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var majorVersion = regexp.MustCompile(`/v([2-9]|[1-9][0-9]+)$`)

func (v *collector) resolveMethods(file *ast.File, filename string, fn *ast.FuncDecl, decl *Declaration) {
	if v.info == nil || v.pkg == nil || fn == nil || fn.Body == nil {
		return
	}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		obj, ok := v.info.Uses[sel.Sel].(*types.Func)
		if !ok {
			return true
		}

		obj = obj.Origin()

		recv := obj.Signature().Recv()
		if recv == nil {
			return true
		}

		named := namedReceiver(recv.Type())
		if named == nil || obj.Pkg() == nil {
			return true
		}

		if obj.Pkg() == v.pkg {
			if filepath.Base(v.fset.Position(named.Obj().Pos()).Filename) == filepath.Base(filename) {
				return true
			}
			decl.Globals.Add(named.Obj().Name(), obj.Name())
			return true
		}

		short := shortImportName(file, obj.Pkg().Path())
		if short == "" {
			return true
		}
		decl.References.Add(short, named.Obj().Name()+"."+obj.Name())
		return true
	})
}

func namedReceiver(t types.Type) *types.Named {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if named, ok := t.(*types.Named); ok {
		return named
	}
	return nil
}

func shortImportName(file *ast.File, importPath string) string {
	for _, spec := range file.Imports {
		p := strings.Trim(spec.Path.Value, `"`)
		if p != importPath {
			continue
		}
		if spec.Name != nil {
			name := spec.Name.Name
			if name == "." || name == "_" {
				return ""
			}
			return name
		}
		if majorVersion.MatchString(p) {
			p = majorVersion.ReplaceAllString(p, "")
		}
		return path.Base(p)
	}
	return ""
}
