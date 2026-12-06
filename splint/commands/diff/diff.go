package diff

import (
	"fmt"
	"io"
	"sort"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/model/loader"
)

type Symbol struct {
	Key string `json:"key"`

	Package string `json:"package"`

	Name string `json:"name"`

	Kind string `json:"kind"`

	Exported bool `json:"exported"`

	Signature string `json:"signature,omitempty"`

	Definition string `json:"definition,omitempty"`

	Underlying string `json:"underlying,omitempty"`

	Fields []Field `json:"fields,omitempty"`
}

type Field struct {
	Name string `json:"name"`

	Type string `json:"type"`

	Tag string `json:"tag,omitempty"`

	Embedded bool `json:"embedded,omitempty"`
}

const (
	fieldAdded   = "added"
	fieldChanged = "changed"
	fieldRemoved = "removed"
)

type FieldChange struct {
	Name string `json:"name"`

	Change string `json:"change"`

	Old *Field `json:"old,omitempty"`
	New *Field `json:"new,omitempty"`
}

type TypeChange struct {
	Key     string `json:"key"`
	Package string `json:"package"`
	Name    string `json:"name"`

	Underlying string `json:"underlying"`

	Fields []FieldChange `json:"fields"`

	Breaking bool `json:"breaking"`
}

func (s Symbol) String() string {
	if s.Signature != "" {
		return s.Signature
	}
	if s.Underlying != "" {
		return s.Kind + " " + s.Name + " " + s.Underlying
	}
	return s.Kind + " " + s.Name
}

func (f Field) String() string {
	if f.Embedded {
		return "embeds " + f.Type
	}
	return f.Name + " " + f.Type
}

func (c FieldChange) Field() Field {
	switch {
	case c.New != nil:
		return *c.New
	case c.Old != nil:
		return *c.Old
	}
	return Field{Name: c.Name}
}

func (c FieldChange) Label(key string) string {
	if field := c.Field(); field.Embedded {
		return key + " " + field.String()
	}
	return key + "." + c.Name
}

type Change struct {
	Key     string `json:"key"`
	Package string `json:"package"`
	Name    string `json:"name"`

	Exported bool `json:"exported"`

	Old string `json:"old"`
	New string `json:"new"`
}

type Result struct {
	Removed []Symbol `json:"removed"`

	Added []Symbol `json:"added"`

	Changed []Change `json:"changed"`

	Types []TypeChange `json:"types"`

	Modules []ModuleChange `json:"modules"`

	Breaking bool `json:"breaking"`
}

func Compare(oldDefs, newDefs []*model.Definition, includeInternal, includeIndirect bool) Result {
	return CompareWith(Options{IncludeInternal: includeInternal, IncludeIndirect: includeIndirect}, oldDefs, newDefs)
}

type Options struct {
	IncludeInternal   bool
	IncludeIndirect   bool
	IncludeUnexported bool
}

func CompareWith(opts Options, oldDefs, newDefs []*model.Definition) Result {
	var (
		old = symbols(oldDefs, opts.IncludeInternal, opts.IncludeUnexported)
		cur = symbols(newDefs, opts.IncludeInternal, opts.IncludeUnexported)
	)

	result := Result{
		Removed: []Symbol{},
		Added:   []Symbol{},
		Changed: []Change{},
		Types:   []TypeChange{},
		Modules: compareModules(modules(oldDefs), modules(newDefs), opts.IncludeIndirect),
	}

	for key, was := range old {
		is, ok := cur[key]
		switch {
		case !ok:
			result.Removed = append(result.Removed, was.symbol)
		case is.normalized != was.normalized:
			result.Changed = append(result.Changed, Change{
				Key:      key,
				Package:  is.symbol.Package,
				Name:     is.symbol.Name,
				Exported: is.symbol.Exported,
				Old:      was.normalized,
				New:      is.normalized,
			})
		default:
			if change, ok := compareFields(key, was, is); ok {
				result.Types = append(result.Types, change)
			}
		}
	}
	for key, is := range cur {
		if _, ok := old[key]; !ok {
			result.Added = append(result.Added, is.symbol)
		}
	}

	sortSymbols(result.Removed)
	sortSymbols(result.Added)
	sort.Slice(result.Changed, func(i, j int) bool { return result.Changed[i].Key < result.Changed[j].Key })
	sort.Slice(result.Types, func(i, j int) bool { return result.Types[i].Key < result.Types[j].Key })

	for _, symbol := range result.Removed {
		result.Breaking = result.Breaking || symbol.Exported
	}
	for _, change := range result.Changed {
		result.Breaking = result.Breaking || change.Exported
	}
	for _, change := range result.Types {
		result.Breaking = result.Breaking || (change.Breaking && exportedKey(cur, old, change.Key))
	}
	return result
}

func exportedKey(cur, old map[string]entry, key string) bool {
	if entry, ok := cur[key]; ok {
		return entry.symbol.Exported
	}
	return old[key].symbol.Exported
}

func compareFields(key string, was, is entry) (TypeChange, bool) {
	change := TypeChange{
		Key:        key,
		Package:    is.symbol.Package,
		Name:       is.symbol.Name,
		Underlying: is.symbol.Underlying,
		Fields:     []FieldChange{},
	}

	isInterface := is.symbol.Underlying == underlyingInterface

	for name, before := range was.fields {
		after, ok := is.fields[name]
		switch {
		case !ok:
			change.Fields = append(change.Fields, FieldChange{
				Name: name, Change: fieldRemoved, Old: fieldPtr(before),
			})
			change.Breaking = true
		case fieldMoved(before, after, isInterface):
			change.Fields = append(change.Fields, FieldChange{
				Name: name, Change: fieldChanged, Old: fieldPtr(before), New: fieldPtr(after),
			})
			change.Breaking = true
		}
	}
	for name, after := range is.fields {
		if _, ok := was.fields[name]; !ok {
			change.Fields = append(change.Fields, FieldChange{
				Name: name, Change: fieldAdded, New: fieldPtr(after),
			})
			change.Breaking = change.Breaking || isInterface
		}
	}

	if len(change.Fields) == 0 {
		return TypeChange{}, false
	}
	sort.Slice(change.Fields, func(i, j int) bool { return change.Fields[i].Name < change.Fields[j].Name })
	return change, true
}

func fieldMoved(before, after Field, isInterface bool) bool {
	if before.Tag != after.Tag || before.Embedded != after.Embedded {
		return true
	}
	if isInterface {
		return normalizeSignature(before.Type) != normalizeSignature(after.Type)
	}
	return before.Type != after.Type
}

func fieldPtr(field Field) *Field {
	return &field
}

func sortSymbols(symbols []Symbol) {
	sort.Slice(symbols, func(i, j int) bool { return symbols[i].Key < symbols[j].Key })
}

func Load(oldFile, newFile string, opts Options) (Result, error) {
	oldDoc, err := loader.Load(oldFile)
	if err != nil {
		return Result{}, fmt.Errorf("read %s: %w", oldFile, err)
	}
	newDoc, err := loader.Load(newFile)
	if err != nil {
		return Result{}, fmt.Errorf("read %s: %w", newFile, err)
	}

	opts.IncludeInternal = opts.IncludeInternal || opts.IncludeUnexported
	return CompareWith(opts, oldDoc.Packages, newDoc.Packages), nil
}

func Write(w io.Writer, result Result, verbose bool) error {
	for _, symbol := range result.Removed {
		fmt.Fprintf(w, "- %s\n", symbol.Key)
		if verbose {
			fmt.Fprintf(w, "    %s\n", symbol)
		}
	}
	for _, change := range result.Changed {
		fmt.Fprintf(w, "~ %s\n", change.Key)
		if verbose {
			fmt.Fprintf(w, "    %s\n    %s\n", change.Old, change.New)
		}
	}
	for _, symbol := range result.Added {
		fmt.Fprintf(w, "+ %s\n", symbol.Key)
		if verbose {
			fmt.Fprintf(w, "    %s\n", symbol)
		}
	}
	for _, change := range result.Types {
		for _, field := range change.Fields {
			fmt.Fprintf(w, "%s %s\n", fieldMarker(field.Change), field.Label(change.Key))
			if verbose {
				if field.Old != nil {
					fmt.Fprintf(w, "    %s\n", field.Old.Type)
				}
				if field.New != nil {
					fmt.Fprintf(w, "    %s\n", field.New.Type)
				}
			}
		}
	}

	for _, change := range result.Modules {
		if verbose {
			fmt.Fprintf(w, "module %s\n", change.Path)
		}
		if change.Go != nil {
			fmt.Fprintf(w, "~ go %s -> %s\n", change.Go.Old, change.Go.New)
		}
		if change.Toolchain != nil {
			fmt.Fprintf(w, "~ toolchain %s -> %s\n", change.Toolchain.Old, change.Toolchain.New)
		}
		for _, require := range change.Requires {
			fmt.Fprintf(w, "%s require %s\n", fieldMarker(require.Change), requireSummary(require))
		}
		for _, replace := range change.Replaces {
			fmt.Fprintf(w, "%s replace %s\n", fieldMarker(replace.Change), replaceSummary(replace))
		}
	}

	summary := fmt.Sprintf("%d removed, %d changed, %d added, %d fields, %d requires", len(result.Removed), len(result.Changed), len(result.Added), countFields(result.Types), countRequires(result.Modules))
	if result.Breaking {
		summary += ", breaking"
	}
	_, err := fmt.Fprintln(w, summary)
	return err
}

func fieldMarker(change string) string {
	switch change {
	case fieldAdded:
		return "+"
	case fieldRemoved:
		return "-"
	}
	return "~"
}

func countFields(types []TypeChange) int {
	count := 0
	for _, change := range types {
		count += len(change.Fields)
	}
	return count
}
