package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"

	"github.com/titpetric/tools/splint/internal/atomicfile"
)

const StatsFilename = "splint.yml"

type Stats struct {
	Imports StatsImports `yaml:"imports"`
}

type StatsImports struct {
	Fixed int `yaml:"fixed"`
}

func StatsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, StatsFilename), nil
}

func LoadStats() (Stats, error) {
	var stats Stats

	path, err := StatsPath()
	if err != nil {
		return stats, err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return stats, nil
	}
	if err != nil {
		return stats, err
	}

	if err := yaml.Unmarshal(data, &stats); err != nil {
		return stats, err
	}
	return stats, nil
}

func AddFixed(n int) error {
	if n <= 0 {
		return nil
	}

	path, err := StatsPath()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		data = nil
	} else if err != nil {
		return err
	}

	document := yaml.MapSlice{}
	comments := yaml.CommentMap{}
	if len(data) > 0 {
		if err := yaml.UnmarshalWithOptions(data, &document, yaml.UseOrderedMap(), yaml.CommentToMap(comments)); err != nil {
			return err
		}
	}

	out, err := yaml.MarshalWithOptions(bump(document, n), yaml.WithComment(comments), yaml.Indent(2))
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return atomicfile.Write(path, out, 0o644)
}

func bump(document yaml.MapSlice, n int) yaml.MapSlice {
	for i, item := range document {
		if key, ok := item.Key.(string); !ok || key != "imports" {
			continue
		}
		imports, ok := item.Value.(yaml.MapSlice)
		if !ok {
			imports = yaml.MapSlice{}
		}
		document[i].Value = bumpFixed(imports, n)
		return document
	}

	return append(document, yaml.MapItem{Key: "imports", Value: bumpFixed(yaml.MapSlice{}, n)})
}

func bumpFixed(imports yaml.MapSlice, n int) yaml.MapSlice {
	for i, item := range imports {
		if key, ok := item.Key.(string); !ok || key != "fixed" {
			continue
		}
		imports[i].Value = asInt(item.Value) + n
		return imports
	}

	return append(imports, yaml.MapItem{Key: "fixed", Value: n})
}

func asInt(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case uint64:
		return int(v)
	case float64:
		return int(v)
	}
	return 0
}
