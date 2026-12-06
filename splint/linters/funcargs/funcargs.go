package funcargs

import (
	"context"
	"fmt"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const Name = "func-args"

const (
	RuleOrder     = "order"
	RuleDuplicate = "duplicate-type"
)

type Linter struct {
	defs model.DefinitionList

	results Results

	metric *Metric
}

func New() *Linter {
	return &Linter{}
}

func (l *Linter) Name() string {
	return Name
}

func (l *Linter) Lint(ctx context.Context, root *model.DocumentRoot) (model.LintReport, error) {
	l.defs = root.Packages
	l.results = Results{}

	for _, def := range root.Packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var considered model.DeclarationList
		for _, decl := range def.Funcs {
			if decl.IsTestScope() {
				continue
			}
			if decl.ArgumentCount == 2 && len(decl.Arguments) == 2 {
				considered = append(considered, decl)
			}
		}

		metric := l.results.count(def.Package, len(def.Funcs), len(considered))
		for _, decl := range considered {
			before := l.results.Len()
			l.check(def, decl)
			if l.results.Len() == before {
				l.results.pass(metric, 1)
			}
		}
		l.metric = metric
	}

	return l.results, nil
}

func (l *Linter) report(def *model.Definition, decl *model.Declaration, rule, message string) {
	l.results.add(l.metric, Result{
		Rule:      rule,
		Symbol:    decl.Symbol(),
		Arguments: decl.Arguments,
		Position:  decl.Position(def.Package),
		Message:   message,
	})
}

func (l *Linter) check(def *model.Definition, decl *model.Declaration) {
	args := decl.Arguments

	nonVariadic := getNonVariadicArgs(args)
	variadics := getVariadicArgs(args)

	if hasTimeDuration(nonVariadic) && !isTimeDurationLast(nonVariadic) {
		expectedOrder := moveTimeDurationToEnd(nonVariadic)
		if len(variadics) > 0 {
			expectedOrder = append(expectedOrder, variadics...)
		}
		l.report(def, decl, RuleOrder, fmt.Sprintf("arguments read %v and should read %v", args, expectedOrder))
		return
	}

	if hasDuplicateTypes(nonVariadic) {
		l.report(def, decl, RuleDuplicate, fmt.Sprintf("takes two parameters of type %s, which a caller can swap without noticing", findDuplicateType(nonVariadic)))
		return
	}

	if hasTimeDuration(nonVariadic) && isTimeDurationLast(nonVariadic) {
		return
	}

	if len(nonVariadic) == 2 && allBuiltinTypes(nonVariadic) {
		return
	}
	if len(nonVariadic) == 2 && nonVariadic[0] == "string" {
		return
	}

	expectedOrder := getExpectedOrderWithDefs(nonVariadic, l.defs)
	if !isCorrectOrder(nonVariadic, expectedOrder) {
		if len(variadics) > 0 {
			expectedOrder = append(expectedOrder, variadics...)
		}
		l.report(def, decl, RuleOrder, fmt.Sprintf("arguments read %v and should read %v", args, expectedOrder))
	}
}

func hasDuplicateTypes(args []string) bool {
	seen := make(map[string]bool)
	for _, arg := range args {
		if seen[arg] {
			return true
		}
		seen[arg] = true
	}
	return false
}

func findDuplicateType(args []string) string {
	seen := make(map[string]bool)
	for _, arg := range args {
		if seen[arg] {
			return arg
		}
		seen[arg] = true
	}
	return ""
}

func isTypeAnInterface(typeName string, defs model.DefinitionList) bool {
	if strings.Contains(typeName, ".") {
		parts := strings.Split(typeName, ".")
		if len(parts) == 2 {
			pkgName := parts[0]
			typeNameOnly := parts[1]
			for _, def := range defs {
				if strings.HasSuffix(def.Package.Path, pkgName) || def.Package.Package == pkgName {
					return isInterfaceInDef(typeNameOnly, def)
				}
			}
		}
		return false
	}

	for _, def := range defs {
		if isInterfaceInDef(typeName, def) {
			return true
		}
	}
	return false
}

func isInterfaceInDef(typeName string, def *model.Definition) bool {
	for _, typeDecl := range def.Types {
		if typeDecl.Name == typeName && typeDecl.Type == "interface" {
			return true
		}
	}
	return false
}

func getNonVariadicArgs(args []string) []string {
	result := make([]string, 0, len(args))
	for _, arg := range args {
		if !strings.HasPrefix(arg, "...") {
			result = append(result, arg)
		}
	}
	return result
}

func getVariadicArgs(args []string) []string {
	result := make([]string, 0, len(args))
	for _, arg := range args {
		if strings.HasPrefix(arg, "...") {
			result = append(result, arg)
		}
	}
	return result
}

func hasTimeDuration(args []string) bool {
	for _, arg := range args {
		if arg == "time.Duration" {
			return true
		}
	}
	return false
}

func isTimeDurationLast(args []string) bool {
	if len(args) == 0 {
		return false
	}
	return args[len(args)-1] == "time.Duration"
}

func moveTimeDurationToEnd(args []string) []string {
	result := make([]string, 0, len(args))
	var timeDuration string

	for _, arg := range args {
		if arg == "time.Duration" {
			timeDuration = arg
		} else {
			result = append(result, arg)
		}
	}

	if timeDuration != "" {
		result = append(result, timeDuration)
	}

	return result
}

func hasVariadicArgs(args []string) bool {
	for _, arg := range args {
		if strings.HasPrefix(arg, "...") {
			return true
		}
	}
	return false
}

func allBuiltinTypes(args []string) bool {
	builtins := map[string]bool{
		"string": true, "int": true, "int8": true, "int16": true, "int32": true, "int64": true,
		"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
		"float32": true, "float64": true, "bool": true, "byte": true, "rune": true,
		"complex64": true, "complex128": true,
	}

	for _, arg := range args {
		clean := strings.TrimPrefix(arg, "*")
		clean = strings.TrimPrefix(clean, "[]")

		if !builtins[clean] && !isMapOrSliceType(arg) {
			return false
		}
	}
	return true
}

func isMapOrSliceType(arg string) bool {
	return strings.HasPrefix(arg, "map[") || strings.HasPrefix(arg, "[]")
}

func isContextType(arg string) bool {
	return strings.HasSuffix(arg, "Context")
}

func isInterfaceType(arg string, interfaces map[string]bool) bool {
	clean := strings.TrimPrefix(arg, "*")
	return interfaces[clean]
}

func isChanType(arg string) bool {
	clean := strings.TrimPrefix(arg, "*")
	return strings.HasPrefix(clean, "chan")
}

func isStructType(arg string) bool {
	clean := strings.TrimPrefix(arg, "*")
	return strings.Contains(clean, ".") || (len(clean) > 0 && clean[0] >= 'A' && clean[0] <= 'Z')
}

func getStructOrder(arg string) int {
	clean := strings.TrimPrefix(arg, "*")
	lowerClean := strings.ToLower(clean)

	if strings.Contains(lowerClean, "config") {
		return 0
	}
	if strings.Contains(lowerClean, "option") {
		return 1
	}
	if strings.Contains(lowerClean, "flag") {
		return 2
	}
	return 3
}

func getInterfaceOrder(arg string) int {
	clean := strings.TrimPrefix(arg, "*")
	lowerClean := strings.ToLower(clean)

	if strings.Contains(lowerClean, "writer") {
		return 0
	}
	if strings.Contains(lowerClean, "reader") {
		return 1
	}
	return 2
}

func getExpectedOrder(args []string) []string {
	return getExpectedOrderWithDefs(args, nil)
}

func getExpectedOrderWithDefs(args []string, defs model.DefinitionList) []string {
	result := make([]string, 0, len(args))

	var contexts []string
	var interfaces []string
	var chans []string
	var structs []string
	var sliceMaps []string
	var builtins []string

	knownInterfaces := make(map[string]bool)
	for _, arg := range args {
		clean := strings.TrimPrefix(arg, "*")
		if strings.HasPrefix(clean, "[]") || strings.HasPrefix(clean, "map[") {
			continue
		}

		if defs != nil && isTypeAnInterface(clean, defs) {
			knownInterfaces[clean] = true
			continue
		}

		lowerClean := strings.ToLower(clean)
		if strings.Contains(lowerClean, "handler") || strings.Contains(lowerClean, "writer") ||
			strings.Contains(lowerClean, "reader") || strings.Contains(lowerClean, "fs") ||
			strings.Contains(lowerClean, "closer") || strings.Contains(lowerClean, "listener") ||
			strings.Contains(lowerClean, "router") || strings.Contains(clean, ".") {
			knownInterfaces[clean] = true
		}
	}

	for _, arg := range args {
		if isContextType(arg) {
			contexts = append(contexts, arg)
		} else if isInterfaceType(arg, knownInterfaces) {
			interfaces = append(interfaces, arg)
		} else if isChanType(arg) {
			chans = append(chans, arg)
		} else if isStructType(arg) {
			structs = append(structs, arg)
		} else if isMapOrSliceType(arg) {
			sliceMaps = append(sliceMaps, arg)
		} else {
			builtins = append(builtins, arg)
		}
	}

	sortInterfaces(interfaces)
	sortStructs(structs)

	result = append(result, contexts...)
	result = append(result, interfaces...)
	result = append(result, chans...)
	result = append(result, structs...)
	result = append(result, sliceMaps...)
	result = append(result, builtins...)

	return result
}

func sortInterfaces(interfaces []string) {
	for i := 0; i < len(interfaces)-1; i++ {
		for j := i + 1; j < len(interfaces); j++ {
			if getInterfaceOrder(interfaces[i]) > getInterfaceOrder(interfaces[j]) {
				interfaces[i], interfaces[j] = interfaces[j], interfaces[i]
			}
		}
	}
}

func sortStructs(structs []string) {
	for i := 0; i < len(structs)-1; i++ {
		for j := i + 1; j < len(structs); j++ {
			if getStructOrder(structs[i]) > getStructOrder(structs[j]) {
				structs[i], structs[j] = structs[j], structs[i]
			}
		}
	}
}

func isCorrectOrder(args []string, expected []string) bool {
	if len(args) != len(expected) {
		return false
	}
	for i := range args {
		if args[i] != expected[i] {
			return false
		}
	}
	return true
}
