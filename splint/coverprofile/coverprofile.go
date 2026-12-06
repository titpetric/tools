package coverprofile

import (
	"fmt"

	"golang.org/x/tools/cover"

	"github.com/titpetric/tools/splint/model"
)

func Apply(root *model.DocumentRoot, filename string) error {
	profiles, err := cover.ParseProfiles(filename)
	if err != nil {
		return fmt.Errorf("read coverage profile %s: %w", filename, err)
	}

	Overlay(root, profiles)
	return nil
}

func Overlay(root *model.DocumentRoot, profiles []*cover.Profile) {
	if root == nil {
		return
	}

	blocks := index(profiles)

	for _, def := range root.Packages {
		if def == nil {
			continue
		}

		total := statements{}
		summed := model.Complexity{}

		for _, decl := range def.Funcs {
			if decl.Complexity == nil {
				continue
			}

			summed.Cognitive += decl.Complexity.Cognitive
			summed.Cyclomatic += decl.Complexity.Cyclomatic
			summed.Lines += decl.Complexity.Lines

			counted := count(blocks[key(def.Package.ImportPath, decl.File)], decl.Line, decl.Line+decl.Complexity.Lines-1)
			decl.Complexity.Coverage = counted.percent()

			total.covered += counted.covered
			total.total += counted.total
		}

		summed.Coverage = total.percent()
		def.Package.Complexity = &summed
	}
}

func index(profiles []*cover.Profile) map[string][]cover.ProfileBlock {
	out := make(map[string][]cover.ProfileBlock, len(profiles))
	for _, profile := range profiles {
		if profile == nil {
			continue
		}
		out[profile.FileName] = append(out[profile.FileName], profile.Blocks...)
	}
	return out
}

func key(importPath, file string) string {
	if importPath == "" {
		return file
	}
	return importPath + "/" + file
}

func count(blocks []cover.ProfileBlock, from, to int) statements {
	var out statements

	for _, block := range blocks {
		if block.StartLine < from || block.StartLine > to {
			continue
		}
		out.total += block.NumStmt
		if block.Count > 0 {
			out.covered += block.NumStmt
		}
	}

	return out
}

type statements struct {
	covered int
	total   int
}

func (s statements) percent() float64 {
	if s.total == 0 {
		return 0
	}
	return 100 * float64(s.covered) / float64(s.total)
}
