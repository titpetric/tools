package wraphandler

import (
	"context"
	"fmt"
	"unicode"

	"github.com/titpetric/tools/splint/model"
)

const Name = "wraphandler"

const RuleUnwrapped = "unwrapped"

const (
	responseWriter = "http.ResponseWriter"
	requestPointer = "*http.Request"
)

type Linter struct{}

func New() *Linter {
	return &Linter{}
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
		if def.Package.TestPackage {
			continue
		}

		found := handlers(def)
		if len(found) == 0 {
			continue
		}

		metric := results.count(def.Package, len(found))
		for _, decl := range found {
			if hasWrapper(def, decl) {
				metric.Wrapped++
				continue
			}
			results.add(Result{
				Rule:     RuleUnwrapped,
				Symbol:   decl.Symbol(),
				Position: decl.Position(def.Package),
				Message: fmt.Sprintf("%s is an http.HandlerFunc with no %s(w, r) error behind it, so only a server can call it",
					decl.Symbol(), wrapperSymbol(decl)),
			})
		}
	}

	return results, nil
}

func handlers(def *model.Definition) model.DeclarationList {
	var found model.DeclarationList
	for _, decl := range def.Funcs {
		if !decl.IsExported() || decl.IsTestScope() || generated(def, decl) {
			continue
		}
		if isHandler(decl) {
			found = append(found, decl)
		}
	}
	return found
}

func generated(def *model.Definition, decl *model.Declaration) bool {
	file, known := def.Files.Find(decl.File)
	return known && file.Generated
}

func isHandler(decl *model.Declaration) bool {
	if decl.Kind != model.FuncKind || len(decl.Returns) > 0 {
		return false
	}
	if len(decl.Arguments) != 2 {
		return false
	}
	return decl.Arguments[0] == responseWriter && decl.Arguments[1] == requestPointer
}

func hasWrapper(def *model.Definition, handler *model.Declaration) bool {
	name := wrapperName(handler.Name)
	receiver := handler.ReceiverTypeRef()

	for _, decl := range def.Funcs {
		if decl.Name != name || decl.ReceiverTypeRef() != receiver {
			continue
		}
		if decl.IsTestScope() {
			continue
		}
		if len(decl.Returns) == 1 && decl.Returns[0] == "error" {
			return true
		}
	}
	return false
}

func wrapperName(name string) string {
	runes := []rune(name)
	if len(runes) == 0 {
		return ""
	}
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func wrapperSymbol(decl *model.Declaration) string {
	name := wrapperName(decl.Name)
	if decl.Receiver != "" {
		return decl.ReceiverTypeRef() + "." + name
	}
	return name
}
