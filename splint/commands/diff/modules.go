package diff

import (
	"sort"

	"github.com/titpetric/tools/splint/model"
)

const (
	requireAdded   = fieldAdded
	requireChanged = fieldChanged
	requireRemoved = fieldRemoved
)

type Require struct {
	Path    string `json:"path"`
	Version string `json:"version"`

	Indirect bool `json:"indirect,omitempty"`
}

type Replace struct {
	Path    string `json:"path"`
	Version string `json:"version,omitempty"`

	NewPath    string `json:"newPath"`
	NewVersion string `json:"newVersion,omitempty"`
}

type RequireChange struct {
	Path string `json:"path"`

	Change string `json:"change"`

	Old *Require `json:"old,omitempty"`
	New *Require `json:"new,omitempty"`
}

type ReplaceChange struct {
	Path    string `json:"path"`
	Version string `json:"version,omitempty"`

	Change string `json:"change"`

	Old *Replace `json:"old,omitempty"`
	New *Replace `json:"new,omitempty"`
}

type VersionChange struct {
	Old string `json:"old,omitempty"`
	New string `json:"new,omitempty"`
}

type ModuleChange struct {
	Path string `json:"path"`

	Go        *VersionChange `json:"go,omitempty"`
	Toolchain *VersionChange `json:"toolchain,omitempty"`

	Requires []RequireChange `json:"requires,omitempty"`

	Replaces []ReplaceChange `json:"replaces,omitempty"`
}

func modules(defs []*model.Definition) map[string]*model.Module {
	result := make(map[string]*model.Module)
	for _, def := range defs {
		if def.Module == nil || def.Module.Path == "" {
			continue
		}
		if _, ok := result[def.Module.Path]; !ok {
			result[def.Module.Path] = def.Module
		}
	}
	return result
}

func compareModules(old, cur map[string]*model.Module, includeIndirect bool) []ModuleChange {
	paths := make(map[string]struct{}, len(old)+len(cur))
	for path := range old {
		paths[path] = struct{}{}
	}
	for path := range cur {
		paths[path] = struct{}{}
	}

	result := []ModuleChange{}
	for path := range paths {
		if change, ok := compareModule(path, old[path], cur[path], includeIndirect); ok {
			result = append(result, change)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Path < result[j].Path })
	return result
}

func compareModule(path string, was, is *model.Module, includeIndirect bool) (ModuleChange, bool) {
	if was == nil {
		was = &model.Module{}
	}
	if is == nil {
		is = &model.Module{}
	}

	change := ModuleChange{
		Path:      path,
		Go:        versionChange(was.GoVersion, is.GoVersion),
		Toolchain: versionChange(was.Toolchain, is.Toolchain),
		Requires:  compareRequires(was.Requires, is.Requires, includeIndirect),
		Replaces:  compareReplaces(was.Replaces, is.Replaces),
	}

	moved := change.Go != nil || change.Toolchain != nil ||
		len(change.Requires) > 0 || len(change.Replaces) > 0
	if !moved {
		return ModuleChange{}, false
	}
	return change, true
}

func compareRequires(was, is []model.Require, includeIndirect bool) []RequireChange {
	var (
		old    = requireIndex(was)
		cur    = requireIndex(is)
		result []RequireChange
	)

	for path, before := range old {
		after, ok := cur[path]
		switch {
		case !ok:
			if includeIndirect || !before.Indirect {
				result = append(result, RequireChange{
					Path: path, Change: requireRemoved, Old: requirePtr(before),
				})
			}
		case before != after:
			if includeIndirect || !before.Indirect || !after.Indirect {
				result = append(result, RequireChange{
					Path: path, Change: requireChanged,
					Old: requirePtr(before), New: requirePtr(after),
				})
			}
		}
	}
	for path, after := range cur {
		if _, ok := old[path]; ok {
			continue
		}
		if includeIndirect || !after.Indirect {
			result = append(result, RequireChange{
				Path: path, Change: requireAdded, New: requirePtr(after),
			})
		}
	}

	sort.Slice(result, func(i, j int) bool { return result[i].Path < result[j].Path })
	return result
}

func compareReplaces(was, is []model.Replace) []ReplaceChange {
	var (
		old    = replaceIndex(was)
		cur    = replaceIndex(is)
		result []ReplaceChange
	)

	for key, before := range old {
		after, ok := cur[key]
		switch {
		case !ok:
			result = append(result, ReplaceChange{
				Path: before.Path, Version: before.Version,
				Change: requireRemoved, Old: replacePtr(before),
			})
		case before != after:
			result = append(result, ReplaceChange{
				Path: before.Path, Version: before.Version,
				Change: requireChanged,
				Old:    replacePtr(before), New: replacePtr(after),
			})
		}
	}
	for key, after := range cur {
		if _, ok := old[key]; !ok {
			result = append(result, ReplaceChange{
				Path: after.Path, Version: after.Version,
				Change: requireAdded, New: replacePtr(after),
			})
		}
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Path != result[j].Path {
			return result[i].Path < result[j].Path
		}
		return result[i].Version < result[j].Version
	})
	return result
}

func requireIndex(requires []model.Require) map[string]Require {
	index := make(map[string]Require, len(requires))
	for _, require := range requires {
		index[require.Path] = Require{
			Path:     require.Path,
			Version:  require.Version,
			Indirect: require.Indirect,
		}
	}
	return index
}

func replaceIndex(replaces []model.Replace) map[string]Replace {
	index := make(map[string]Replace, len(replaces))
	for _, replace := range replaces {
		entry := Replace{
			Path:       replace.Path,
			Version:    replace.Version,
			NewPath:    replace.NewPath,
			NewVersion: replace.NewVersion,
		}
		index[entry.Path+"@"+entry.Version] = entry
	}
	return index
}

func versionChange(was, is string) *VersionChange {
	if was == is {
		return nil
	}
	return &VersionChange{Old: was, New: is}
}

func requirePtr(require Require) *Require {
	return &require
}

func replacePtr(replace Replace) *Replace {
	return &replace
}

func requireSummary(change RequireChange) string {
	switch change.Change {
	case requireChanged:
		line := change.Path + " " + change.Old.Version
		if change.Old.Version != change.New.Version {
			line += " -> " + change.New.Version
		}
		if change.Old.Indirect != change.New.Indirect {
			line += " (" + indirectWord(change.Old.Indirect) + " -> " + indirectWord(change.New.Indirect) + ")"
		}
		return line
	case requireRemoved:
		return requireLine(*change.Old)
	}
	return requireLine(*change.New)
}

func requireLine(require Require) string {
	line := require.Path + " " + require.Version
	if require.Indirect {
		line += " // indirect"
	}
	return line
}

func indirectWord(indirect bool) string {
	if indirect {
		return "indirect"
	}
	return "direct"
}

func replaceSummary(change ReplaceChange) string {
	switch change.Change {
	case requireChanged:
		return replaceLine(*change.Old) + " -> " + replaceTarget(*change.New)
	case requireRemoved:
		return replaceLine(*change.Old)
	}
	return replaceLine(*change.New)
}

func replaceLine(replace Replace) string {
	line := replace.Path
	if replace.Version != "" {
		line += " " + replace.Version
	}
	return line + " => " + replaceTarget(replace)
}

func replaceTarget(replace Replace) string {
	if replace.NewVersion == "" {
		return replace.NewPath
	}
	return replace.NewPath + " " + replace.NewVersion
}

func countRequires(changes []ModuleChange) int {
	count := 0
	for _, change := range changes {
		count += len(change.Requires) + len(change.Replaces)
	}
	return count
}
