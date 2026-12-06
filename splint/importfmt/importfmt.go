package importfmt

import (
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const (
	GroupStd = "std"

	GroupBlanked = "blanked"
	GroupDotted  = "dotted"

	GroupGeneral = "general"
	GroupCompany = "company"
	GroupProject = "project"
)

var DefaultOrder = []string{GroupStd, GroupBlanked, GroupGeneral, GroupCompany, GroupProject, GroupDotted}

var majorVersion = regexp.MustCompile(`/v([2-9]|[1-9][0-9]+)$`)

type Options struct {
	Order []string

	Company []string

	Project string

	SetAlias bool
}

func NewOptions() Options {
	return Options{Order: slices.Clone(DefaultOrder), SetAlias: true}
}

func (o Options) order() []string {
	if len(o.Order) == 0 {
		return DefaultOrder
	}

	out := make([]string, 0, len(DefaultOrder))
	for _, group := range o.Order {
		if slices.Contains(DefaultOrder, group) && !slices.Contains(out, group) {
			out = append(out, group)
		}
	}
	for _, group := range DefaultOrder {
		if !slices.Contains(out, group) {
			out = append(out, group)
		}
	}

	return out
}

func Group(spec model.ImportSpec, opts Options) string {
	switch spec.Name {
	case ".":
		return GroupDotted
	case "_":
		return GroupBlanked
	}

	if standard(spec.Path) {
		return GroupStd
	}
	if under(spec.Path, opts.Project) {
		return GroupProject
	}
	for _, prefix := range opts.Company {
		if under(spec.Path, prefix) {
			return GroupCompany
		}
	}

	return GroupGeneral
}

func standard(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

func under(importPath, prefix string) bool {
	prefix = strings.TrimSuffix(prefix, "/")
	if prefix == "" {
		return false
	}
	return importPath == prefix || strings.HasPrefix(importPath, prefix+"/")
}

func Normalize(spec model.ImportSpec, opts Options) model.ImportSpec {
	switch spec.Name {
	case "_", ".":
		return spec
	case path.Base(spec.Path):
		if !majorVersion.MatchString(spec.Path) {
			spec.Name = ""
		}
	}

	if opts.SetAlias && spec.Name == "" && majorVersion.MatchString(spec.Path) {
		if name := model.BaseName(spec.Path); model.IsPackageName(name) {
			spec.Name = name
		}
	}

	return spec
}

func Canonical(specs []model.ImportSpec, opts Options) []model.ImportSpec {
	order := opts.order()

	out := make([]model.ImportSpec, 0, len(specs))
	at := map[string]int{}

	for _, spec := range specs {
		spec = Normalize(spec, opts)
		spec.Break = false
		spec.Line = 0

		key := spec.Name + " " + spec.Path
		if index, seen := at[key]; seen {
			if out[index].Doc == "" {
				out[index].Doc = spec.Doc
			}
			if out[index].Comment == "" {
				out[index].Comment = spec.Comment
			}
			continue
		}

		at[key] = len(out)
		out = append(out, spec)
	}

	sort.SliceStable(out, func(i, j int) bool {
		left, right := slices.Index(order, Group(out[i], opts)), slices.Index(order, Group(out[j], opts))
		if left != right {
			return left < right
		}
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Name < out[j].Name
	})

	previous := ""
	for i := range out {
		group := Group(out[i], opts)
		out[i].Break = i > 0 && group != previous
		previous = group
	}

	return out
}

func Format(specs []model.ImportSpec, opts Options) string {
	return Render(Canonical(specs, opts), "")
}

func Render(specs []model.ImportSpec, tail string) string {
	if len(specs) == 0 {
		return ""
	}

	out := &strings.Builder{}
	out.WriteString("import (\n")

	for i, spec := range specs {
		if spec.Break && i > 0 {
			out.WriteString("\n")
		}
		for _, line := range docLines(spec.Doc) {
			out.WriteString(line)
			out.WriteString("\n")
		}
		out.WriteString("\t")
		out.WriteString(spec.Literal())
		if spec.Comment != "" {
			out.WriteString(" // ")
			out.WriteString(spec.Comment)
		}
		out.WriteString("\n")
	}

	for _, line := range docLines(tail) {
		out.WriteString(line)
		out.WriteString("\n")
	}

	out.WriteString(")")
	return out.String()
}

func docLines(doc string) []string {
	if doc == "" {
		return nil
	}

	lines := strings.Split(doc, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if line = strings.TrimRight(line, " \t"); line == "" {
			out = append(out, "\t//")
			continue
		}
		out = append(out, "\t// "+line)
	}

	return out
}

func Parse(literal string) (model.ImportSpec, bool) {
	literal = strings.TrimSpace(literal)

	open := strings.IndexByte(literal, '"')
	if open < 0 {
		return model.ImportSpec{}, false
	}
	close := strings.LastIndexByte(literal, '"')
	if close <= open {
		return model.ImportSpec{}, false
	}

	importPath, err := strconv.Unquote(literal[open : close+1])
	if err != nil || importPath == "" {
		return model.ImportSpec{}, false
	}

	return model.ImportSpec{
		Name: strings.TrimSpace(literal[:open]),
		Path: importPath,
	}, true
}

func FormatLiterals(literals []string, opts Options) string {
	specs := make([]model.ImportSpec, 0, len(literals))
	for _, literal := range literals {
		if spec, ok := Parse(literal); ok {
			specs = append(specs, spec)
		}
	}
	return Format(specs, opts)
}
