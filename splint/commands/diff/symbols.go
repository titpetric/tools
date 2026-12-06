package diff

import (
	"go/ast"
	"go/token"
	"sort"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const (
	kindType  = "type"
	kindConst = "const"
	kindVar   = "var"
	kindFunc  = "func"
)

const (
	underlyingStruct    = "struct"
	underlyingInterface = "interface"
)

type entry struct {
	symbol Symbol

	normalized string

	fields map[string]Field
}

func symbols(defs []*model.Definition, includeInternal, includeUnexported bool) map[string]entry {
	result := make(map[string]entry)
	for _, def := range defs {
		if def.TestPackage || def.Package.Package == "main" {
			continue
		}
		if !includeInternal && isInternal(def.ImportPath) {
			continue
		}

		lists := []struct {
			kind  string
			decls model.DeclarationList
		}{
			{kindType, def.Types},
			{kindConst, def.Consts},
			{kindVar, def.Vars},
			{kindFunc, def.Funcs},
		}
		for _, list := range lists {
			for _, decl := range list.decls {
				for _, name := range declNames(decl, includeUnexported) {
					symbol := Symbol{
						Key:      def.ImportPath + "." + name,
						Package:  def.ImportPath,
						Name:     name,
						Kind:     list.kind,
						Exported: exportedSymbol(def.ImportPath, name),
					}
					var (
						normalized string
						fields     map[string]Field
					)
					switch {
					case list.kind == kindFunc && decl.Signature != "":
						symbol.Signature = signature(decl)
						normalized = normalizeSignature(decl.Signature)
					case list.kind == kindType:
						symbol.Definition = sourceWithoutDoc(decl.Source)
						symbol.Underlying = underlying(decl)
						symbol.Fields = exportedFields(decl)

						normalized = "type " + name + " " + symbol.Underlying
						fields = fieldIndex(symbol.Fields)
					}
					result[symbol.Key] = entry{symbol: symbol, normalized: normalized, fields: fields}
				}
			}
		}
	}
	return result
}

func declNames(decl *model.Declaration, includeUnexported bool) []string {
	if !includeUnexported && decl.Receiver != "" && !ast.IsExported(model.TypeRef(decl.Receiver)) {
		return nil
	}

	var names []string
	for _, name := range decl.GetNames() {
		if !includeUnexported && !ast.IsExported(name) {
			continue
		}
		names = append(names, strings.Trim(decl.Receiver+"."+name, "*."))
	}
	return names
}

func underlying(decl *model.Declaration) string {
	if decl.Type == "" {
		return underlyingStruct
	}
	return decl.Type
}

func exportedFields(decl *model.Declaration) []Field {
	var fields []Field
	for _, field := range decl.Fields {
		name, embedded := fieldName(field)
		if !ast.IsExported(name) {
			continue
		}
		fields = append(fields, Field{
			Name:     name,
			Type:     field.Type,
			Tag:      field.Tag,
			Embedded: embedded,
		})
	}
	sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
	return fields
}

func fieldName(field *model.Field) (name string, embedded bool) {
	if field.Name != "" {
		return field.Name, false
	}

	name = strings.TrimPrefix(field.Type, "*")
	if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
		name = name[dot+1:]
	}
	return name, true
}

func fieldIndex(fields []Field) map[string]Field {
	index := make(map[string]Field, len(fields))
	for _, field := range fields {
		index[field.Name] = field
	}
	return index
}

func signature(decl *model.Declaration) string {
	if decl.Receiver != "" {
		return "func (" + decl.Receiver + ") " + decl.Signature
	}
	return "func " + decl.Signature
}

func sourceWithoutDoc(source string) string {
	source = strings.TrimSpace(source)
	for strings.HasPrefix(source, "//") {
		_, rest, ok := strings.Cut(source, "\n")
		if !ok {
			return ""
		}
		source = strings.TrimSpace(rest)
	}
	return source
}

func isInternal(importPath string) bool {
	for _, segment := range strings.Split(importPath, "/") {
		if segment == "internal" {
			return true
		}
	}
	return false
}

func normalizeSignature(signature string) string {
	open := strings.IndexByte(signature, '(')
	if open < 0 {
		return signature
	}
	end := matchParen(signature, open)
	if end < 0 {
		return signature
	}

	params := splitParams(signature[open+1 : end])
	for i, param := range params {
		params[i] = stripParamName(param)
	}
	return signature[:open+1] + strings.Join(params, ", ") + signature[end:]
}

func matchParen(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func splitParams(params string) []string {
	if strings.TrimSpace(params) == "" {
		return nil
	}

	var (
		result []string
		depth  int
		start  int
	)
	for i := 0; i < len(params); i++ {
		switch params[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 && i+1 < len(params) && params[i+1] == ' ' {
				result = append(result, params[start:i])
				start = i + 2
				i++
			}
		}
	}
	return append(result, params[start:])
}

func stripParamName(param string) string {
	param = strings.TrimSpace(param)
	space := strings.IndexByte(param, ' ')
	if space < 0 || !isNameList(param[:space]) {
		return param
	}
	return param[space+1:]
}

func isNameList(s string) bool {
	if s == "" {
		return false
	}
	for _, name := range strings.Split(s, ",") {
		if !token.IsIdentifier(name) {
			return false
		}
	}
	return true
}

func exportedSymbol(importPath, name string) bool {
	if isInternal(importPath) {
		return false
	}
	for _, part := range strings.Split(name, ".") {
		if !ast.IsExported(part) {
			return false
		}
	}
	return true
}
