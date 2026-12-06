package grouping

import (
	"path"
	"strings"

	"github.com/titpetric/tools/splint/filescope"
	"github.com/titpetric/tools/splint/model"
)

type symbol struct {
	kind string

	name     string
	receiver string

	file     string
	position model.Position

	fallback string
}

func (s symbol) String() string {
	if s.receiver != "" {
		return s.receiver + "." + s.name
	}
	return s.name
}

func (s symbol) match() (expected []string, total int, matched bool) {
	name, receiver := s.name, s.receiver
	if receiver == "" {
		receiver, name = name, ""
	}

	base := path.Base(s.file)
	baseStem := strings.TrimSuffix(base, ".go")

	accepted := matchFilenames(name, receiver, s.fallback)
	expected, total = s.canonical(), len(accepted)

	if checkPatterns(accepted, base, baseStem) {
		return expected, total, true
	}

	if name == "" || receiver == "" {
		return expected, total, false
	}

	for _, part := range splitCamelCase(receiver) {
		if checkPatterns(matchFilenames(name, part, s.fallback), base, baseStem) {
			return expected, total, true
		}
	}

	for _, part := range splitCamelCase(name) {
		if checkPatterns(matchFilenames(part, receiver, s.fallback), base, baseStem) {
			return expected, total, true
		}
		if checkPatterns(matchFilenames(part, "", s.fallback), base, baseStem) {
			return expected, total, true
		}
	}

	if checkPatterns(matchFilenames(name, "", s.fallback), base, baseStem) {
		return expected, total, true
	}

	return expected, total, false
}

func (s symbol) canonical() []string {
	name, receiver := s.name, s.receiver
	if receiver == "" {
		receiver, name = name, ""
	}

	var locations []string
	if name != "" && receiver != "" {
		locations = append(locations, matchFilename(receiver+name))
	}
	if receiver != "" {
		locations = append(locations, matchFilename(receiver))
	}
	if name != "" {
		locations = append(locations, matchFilename(name))
	}
	return locations
}

func collect(def *model.Definition) ([]symbol, int) {
	generated := generatedFiles(def)
	fallback := def.Package.Package + "*.go"
	scope := filescope.New([]*model.Definition{def})

	var (
		symbols   []symbol
		contained int
	)

	for _, decl := range def.Types {
		if decl.Type != "" || decl.IsTestScope() || generated[decl.File] {
			continue
		}
		if scope.SelfContained(decl.File) {
			contained += countExported(decl.GetNames())
			continue
		}
		for _, name := range decl.GetNames() {
			if !isExported(name) {
				continue
			}
			symbols = append(symbols, symbol{
				kind:     "type",
				name:     name,
				file:     decl.File,
				position: decl.Position(def.Package),
				fallback: fallback,
			})
		}
	}

	for _, decl := range def.Funcs {
		if decl.IsTestScope() || generated[decl.File] || !isExported(decl.Name) {
			continue
		}
		if scope.SelfContained(decl.File) {
			contained++
			continue
		}

		owner := receiverName(decl.Receiver)
		if owner == "" {
			owner = returnName(decl)
		}
		if !isExported(owner) {
			continue
		}

		symbols = append(symbols, symbol{
			kind:     "func",
			name:     decl.Name,
			receiver: owner,
			file:     decl.File,
			position: decl.Position(def.Package),
			fallback: fallback,
		})
	}

	return symbols, contained
}

func countExported(names []string) int {
	count := 0
	for _, name := range names {
		if isExported(name) {
			count++
		}
	}
	return count
}

func generatedFiles(def *model.Definition) map[string]bool {
	files := map[string]bool{}
	for _, file := range def.Files {
		if file.Generated {
			files[file.Name] = true
		}
	}
	return files
}

func receiverName(receiver string) string {
	name := model.TypeRef(receiver)
	if index := strings.IndexByte(name, '['); index >= 0 {
		name = name[:index]
	}
	return name
}

func returnName(decl *model.Declaration) string {
	if len(decl.Returns) == 0 {
		return ""
	}

	name := strings.TrimLeft(decl.Returns[0], "*")
	if strings.ContainsAny(name, "[]{}() \t,") {
		return ""
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		return name[index+1:]
	}
	if decl.HasTypeParam(name) {
		return ""
	}
	return name
}
