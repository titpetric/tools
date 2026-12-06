package collector

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/fzipp/gocyclo"
	"github.com/uudashr/gocognit"

	"github.com/titpetric/tools/splint/model"
)

func complexity(fset *token.FileSet, in *ast.FuncDecl) *model.Complexity {
	from := fset.Position(in.Pos()).Line
	to := fset.Position(in.End()).Line

	return &model.Complexity{
		Cognitive:  gocognit.Complexity(in),
		Cyclomatic: gocyclo.Complexity(in),
		Lines:      to - from + 1,
		Exits:      exits(in.Body),
		Blocks:     blocks(in.Body),
	}
}

func blocks(body *ast.BlockStmt) int {
	if body == nil {
		return 0
	}

	count := 0
	ast.Inspect(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.BlockStmt, *ast.CompositeLit, *ast.StructType, *ast.InterfaceType:
			count++
		}
		return true
	})
	return count - 1
}

func exits(body *ast.BlockStmt) int {
	if body == nil {
		return 0
	}

	count := 0
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			count++
		case *ast.CallExpr:
			if ends(node) {
				count++
			}
		}
		return true
	})

	if n := len(body.List); n == 0 || !terminal(body.List[n-1]) {
		count++
	}
	return count
}

func terminal(stmt ast.Stmt) bool {
	switch stmt := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		call, ok := stmt.X.(*ast.CallExpr)
		return ok && ends(call)
	}
	return false
}

func ends(call *ast.CallExpr) bool {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return fun.Name == "panic"
	case *ast.SelectorExpr:
		pkg, ok := fun.X.(*ast.Ident)
		if !ok {
			return false
		}
		return pkg.Name == "os" && fun.Sel.Name == "Exit" ||
			pkg.Name == "log" && strings.HasPrefix(fun.Sel.Name, "Fatal")
	}
	return false
}
