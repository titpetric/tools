package gomod

import (
	"os"
	"path/filepath"
	"sort"

	"golang.org/x/mod/modfile"

	"github.com/titpetric/tools/splint/model"
)

func Read(filename string) (*model.Module, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	parsed, err := modfile.Parse(filename, data, nil)
	if err != nil {
		return nil, err
	}

	module := moduleFrom(parsed)

	module.Sums, _ = ReadSum(filepath.Join(filepath.Dir(filename), "go.sum"))

	return module, nil
}

func Find(dir string) (*model.Module, error) {
	current, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	for {
		filename := filepath.Join(current, "go.mod")
		if _, err := os.Stat(filename); err == nil {
			return Read(filename)
		}

		parent := filepath.Dir(current)
		if parent == current {
			return nil, nil
		}
		current = parent
	}
}

func moduleFrom(parsed *modfile.File) *model.Module {
	result := &model.Module{}

	if parsed.Module != nil {
		result.Path = parsed.Module.Mod.Path
	}
	if parsed.Go != nil {
		result.GoVersion = parsed.Go.Version
	}
	if parsed.Toolchain != nil {
		result.Toolchain = parsed.Toolchain.Name
	}

	for _, require := range parsed.Require {
		result.Requires = append(result.Requires, model.Require{
			Path:     require.Mod.Path,
			Version:  require.Mod.Version,
			Indirect: require.Indirect,
		})
	}
	sort.Slice(result.Requires, func(i, j int) bool {
		return result.Requires[i].Path < result.Requires[j].Path
	})

	for _, replace := range parsed.Replace {
		result.Replaces = append(result.Replaces, model.Replace{
			Path:       replace.Old.Path,
			Version:    replace.Old.Version,
			NewPath:    replace.New.Path,
			NewVersion: replace.New.Version,
		})
	}
	sort.Slice(result.Replaces, func(i, j int) bool {
		if result.Replaces[i].Path != result.Replaces[j].Path {
			return result.Replaces[i].Path < result.Replaces[j].Path
		}
		return result.Replaces[i].Version < result.Replaces[j].Version
	})

	return result
}
