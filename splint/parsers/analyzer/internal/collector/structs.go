package collector

import (
	"go/ast"
	"strings"

	"github.com/titpetric/tools/splint/model"

	. "github.com/titpetric/tools/splint/parsers/analyzer/internal/ast"
)

func (p *collector) collectStructFields(out *model.Declaration, file *ast.File, decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		switch obj := spec.(type) {
		case *ast.TypeSpec:
			switch val := obj.Type.(type) {
			case *ast.StructType:
				p.parseStruct(out, file, obj, val)
			case *ast.InterfaceType:
				out.Type = "interface"
				for _, field := range val.Methods.List {
					if len(field.Names) == 0 {
						out.Fields = append(out.Fields, &model.Field{
							Type: "interface",
						})
						continue
					}
					for _, name := range field.Names {
						out.Fields = append(out.Fields, &model.Field{
							Name: name.Name,
							Type: p.functionType(name.Name, field.Type.(*ast.FuncType)),
						})
					}
				}
			case *ast.Ident:
				out.Type = val.Name
			default:
				out.Type = p.symbolType(file, obj.Type)
			}
		default:
		}
	}
}

func (p *collector) parseStruct(structInfo *model.Declaration, file *ast.File, spec *ast.TypeSpec, obj *ast.StructType) {
	goPath := structInfo.Name

	if spec != nil && spec.TypeParams != nil {
		names := []string{}
		if spec != nil && spec.TypeParams != nil {
			for _, field := range spec.TypeParams.List {
				var constraint string
				switch t := field.Type.(type) {
				case *ast.Ident:
					constraint = t.Name
				case *ast.SelectorExpr:
					if x, ok := t.X.(*ast.Ident); ok {
						constraint = x.Name + "." + t.Sel.Name
					}
				default:
					constraint = "unknown"
				}

				for _, ident := range field.Names {
					names = append(names, ident.Name+" "+constraint)
				}
			}
		}

		structInfo.Arguments = names
	}

	for _, field := range obj.Fields.List {

		tagValue := ""
		if field.Tag != nil {
			tagValue = string(field.Tag.Value)
			tagValue = strings.Trim(tagValue, "`")
		}

		fieldType := p.symbolType(file, field.Type)

		for _, goName := range fieldNames(field) {
			jsonName := JSONTagName(tagValue)
			if jsonName == "" {
				jsonName = goName
			}
			if jsonName == "-" {
				jsonName = ""
			}

			fieldPath := goName
			if goPath != "" {
				fieldPath = goPath
				if goName != "" {
					fieldPath += "." + goName
				}
			}

			v := &model.Field{
				Doc:     TrimSpace(field.Doc),
				Comment: TrimSpace(field.Comment),

				Name: goName,
				Path: fieldPath,
				Type: fieldType,
				Tag:  tagValue,

				JSONName: jsonName,
			}

			structInfo.Fields = append(structInfo.Fields, v)
		}
	}
	return
}

func fieldNames(field *ast.Field) []string {
	if len(field.Names) == 0 {
		return []string{""}
	}

	names := make([]string, 0, len(field.Names))
	for _, name := range field.Names {
		names = append(names, name.Name)
	}
	return names
}
