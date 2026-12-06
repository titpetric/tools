package simpleparser

import (
	"reflect"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func structFields(src *source, open, close int) model.FieldList {
	if open == close {
		return inlineStructFields(src, open)
	}

	var (
		fields  model.FieldList
		pending []string
	)

	for i := open + 1; i < close; i++ {
		code := strings.TrimSpace(src.codeLine(i))
		if code == "" {
			continue
		}

		if names, ok := nameGroupLine(code); ok {
			pending = append(pending, names...)
			continue
		}

		skip, nested := i, false
		if strings.HasSuffix(code, "{") {
			skip = bodyEnd(src, i)
			nested = skip > i
		}

		written, comment := src.split(i)
		name, typ, tag := splitField(code, written)
		if nested {
			name, typ = nestedField(src, i, skip)
			tagged, _ := src.split(skip)
			tag = fieldTag(tagged)
		}
		if typ == "" {
			i = skip
			continue
		}

		names := strings.Split(name, ",")
		for j := range names {
			names[j] = strings.TrimSpace(names[j])
		}
		names = append(pending, names...)
		pending = nil

		for _, goName := range names {
			fields = append(fields, &model.Field{
				Doc:      docAbove(src, i),
				Comment:  commentOn(comment),
				Name:     goName,
				Path:     fieldPath(src, open, goName),
				Type:     symbolType(typ),
				Tag:      tag,
				JSONName: jsonName(tag, goName),
			})
		}

		i = skip
	}

	return fields
}

func inlineStructFields(src *source, line int) model.FieldList {
	written := src.line(line)
	code := src.codeLine(line)

	open := strings.Index(code, "{")
	close := strings.LastIndex(code, "}")
	if open < 0 || close <= open || close >= len(written) {
		return nil
	}

	var fields model.FieldList
	for _, part := range splitInline(written[open+1 : close]) {
		partCode, _, _ := strip(part, openState{})
		name, typ, tag := splitField(partCode, part)
		if typ == "" {
			continue
		}

		for _, goName := range strings.Split(name, ",") {
			goName = strings.TrimSpace(goName)
			fields = append(fields, &model.Field{
				Name:     goName,
				Path:     fieldPath(src, line, goName),
				Type:     symbolType(typ),
				Tag:      tag,
				JSONName: jsonName(tag, goName),
			})
		}
	}

	return fields
}

func splitInline(list string) []string {
	var parts []string

	start, inTag := 0, false
	for i := 0; i < len(list); i++ {
		switch list[i] {
		case '`':
			inTag = !inTag
		case ';':
			if !inTag {
				parts = append(parts, strings.TrimSpace(list[start:i]))
				start = i + 1
			}
		}
	}

	if rest := strings.TrimSpace(list[start:]); rest != "" || len(parts) > 0 {
		parts = append(parts, rest)
	}
	return parts
}

func interfaceMethods(src *source, from, to int) model.FieldList {
	var fields model.FieldList

	if from == to {
		code := strings.TrimSpace(src.codeLine(from))
		open := strings.Index(code, "{")
		close := strings.LastIndex(code, "}")
		if open < 0 || close <= open {
			return nil
		}
		for _, method := range splitTop(code[open+1:close], ';') {
			if field := interfaceMethod(method); field != nil {
				fields = append(fields, field)
			}
		}
		return fields
	}

	for i := from + 1; i < to; i++ {
		if field := interfaceMethod(strings.TrimSpace(src.codeLine(i))); field != nil {
			fields = append(fields, field)
		}
	}

	return fields
}

func interfaceMethod(code string) *model.Field {
	if code == "" {
		return nil
	}

	open := strings.Index(code, "(")
	if open <= 0 {
		return &model.Field{Type: "interface"}
	}

	name := strings.TrimSpace(code[:open])
	close := matchParen(code, open)
	if name == "" || close < 0 {
		return nil
	}

	params := paramGroups(code[open+1 : close])
	results := resultGroups(strings.TrimSpace(code[close+1:]))

	return &model.Field{
		Name: name,
		Type: signature(name, params, results),
	}
}

func splitField(code, written string) (name, typ, tag string) {
	tag = fieldTag(written)

	if tick := strings.Index(written, "`"); tick >= 0 && tick < len(code) {
		code = strings.TrimSpace(code[:tick])
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return "", "", tag
	}

	head, rest, ok := nameGroup(code)
	if !ok || rest == "" {
		return "", code, tag
	}
	return head, rest, tag
}

func nameGroup(code string) (names, typ string, ok bool) {
	i, last := 0, 0
	for {
		start := i
		for i < len(code) && isIdentifierByte(code[i]) {
			i++
		}
		if i == start {
			return "", "", false
		}
		last = i

		if i < len(code) && code[i] != ' ' && code[i] != '\t' && code[i] != ',' {
			return "", "", false
		}
		for i < len(code) && (code[i] == ' ' || code[i] == '\t') {
			i++
		}
		if i < len(code) && code[i] == ',' {
			i++
			for i < len(code) && (code[i] == ' ' || code[i] == '\t') {
				i++
			}
			continue
		}

		return code[:last], strings.TrimSpace(code[i:]), true
	}
}

func nameGroupLine(code string) ([]string, bool) {
	if !strings.HasSuffix(code, ",") {
		return nil, false
	}

	group := strings.TrimSpace(strings.TrimSuffix(code, ","))
	if group == "" {
		return nil, false
	}

	var names []string
	for _, part := range strings.Split(group, ",") {
		part = strings.TrimSpace(part)
		if !isIdentifier(part) {
			return nil, false
		}
		names = append(names, part)
	}
	return names, true
}

func fieldTag(line string) string {
	open := strings.Index(line, "`")
	if open < 0 {
		return ""
	}
	close := strings.LastIndex(line, "`")
	if close <= open {
		return ""
	}
	return line[open+1 : close]
}

func commentOn(comment string) string {
	text := strings.TrimSpace(comment)
	switch {
	case strings.HasPrefix(text, "//"):
		return strings.TrimSpace(strings.TrimPrefix(text, "//"))
	case strings.HasPrefix(text, "/*"):
		text = strings.TrimPrefix(text, "/*")
		text = strings.TrimSuffix(text, "*/")
		return strings.TrimSpace(text)
	}
	return text
}

func fieldPath(src *source, open int, name string) string {
	code := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(src.codeLine(open)), "type"))
	typeName, _, _ := strings.Cut(code, " ")
	typeName = trimTypeParams(strings.TrimSpace(typeName))

	if typeName == "" {
		return name
	}
	if name == "" {
		return typeName
	}
	return typeName + "." + name
}

func jsonName(tag, name string) string {
	value := reflect.StructTag(tag).Get("json")
	if value == "" {
		return name
	}
	value, _, _ = strings.Cut(value, ",")
	switch value {
	case "":
		return name
	case "-":
		return ""
	}
	return value
}

func nestedField(src *source, open, close int) (name, typ string) {
	written, _ := src.split(open)
	head := strings.TrimSpace(written)

	space := indexTop(head, ' ')
	if space < 0 {
		return "", strings.TrimSpace(src.text(open, close))
	}
	if candidate := strings.TrimSpace(head[:space]); isIdentifier(candidate) {
		name = candidate
		head = strings.TrimSpace(head[space+1:])
	}

	lines := []string{head}
	for i := open + 1; i <= close; i++ {
		line, _ := src.split(i)
		lines = append(lines, strings.TrimRight(line, " \t"))
	}

	last := lines[len(lines)-1]
	if tick := strings.Index(last, "`"); tick >= 0 {
		lines[len(lines)-1] = strings.TrimRight(last[:tick], " \t")
	}

	return name, strings.Join(lines, "\n")
}
