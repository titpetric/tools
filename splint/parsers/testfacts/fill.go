package testfacts

import (
	"go/scanner"
	"go/token"
	"sort"
	"strconv"

	"github.com/titpetric/tools/splint/model"
)

func Fill(def *model.Definition) {
	for _, decl := range def.Order() {
		if !decl.IsTestScope() || decl.Source == "" {
			continue
		}
		decl.Literals = literals(decl.Source)
	}
}

func literals(source string) []string {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(source))

	var s scanner.Scanner
	s.Init(file, []byte(source), nil, 0)

	seen := map[string]bool{}
	var out []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.STRING {
			continue
		}
		value, err := strconv.Unquote(lit)
		if err != nil || value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}

	sort.Strings(out)
	return out
}
