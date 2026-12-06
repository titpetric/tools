package prose

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Baseline struct {
	Name string `json:"name"`
	Size int    `json:"size"`

	Counts  *Counts `json:"counts"`
	Density Density `json:"density"`
}

func CachePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "splint-prose.json"), nil
}

func LoadBaseline(path string, size int) (*Baseline, error) {
	file, pathErr := CachePath()
	if pathErr == nil {
		if held, err := readBaseline(file); err == nil && held.Name == path && held.Size == size {
			return held, nil
		}
	}

	corpus, err := readTree(path)
	if err != nil {
		return nil, err
	}

	baseline := &Baseline{
		Name:    path,
		Size:    size,
		Counts:  Count(corpus, size),
		Density: Measure(corpus),
	}

	if pathErr == nil {
		writeBaseline(file, baseline)
	}

	return baseline, nil
}

func readBaseline(file string) (*Baseline, error) {
	body, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	baseline := &Baseline{}
	if err := json.Unmarshal(body, baseline); err != nil {
		return nil, err
	}
	if baseline.Counts == nil || baseline.Counts.Words == 0 {
		return nil, fmt.Errorf("%s holds no counts", file)
	}

	return baseline, nil
}

func writeBaseline(file string, baseline *Baseline) {
	body, err := json.Marshal(baseline)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return
	}
	os.WriteFile(file, body, 0o644)
}

var baselineSkip = map[string]bool{
	"vendor":   true,
	"testdata": true,
	".git":     true,
}

func readTree(root string) (*Corpus, error) {
	corpus := &Corpus{}

	walk := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if baselineSkip[entry.Name()] {
				return fs.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}

		readGo(corpus, root, path)
		return nil
	}

	if err := filepath.WalkDir(root, walk); err != nil {
		return nil, err
	}
	if len(corpus.Blocks) == 0 {
		return nil, fmt.Errorf("%s holds no Go comments", root)
	}

	return corpus, nil
}

func readGo(corpus *Corpus, root, path string) {
	source, err := os.ReadFile(path)
	if err != nil {
		return
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil || generated(file) {
		return
	}

	name := path
	if rel, relErr := filepath.Rel(root, path); relErr == nil {
		name = filepath.ToSlash(rel)
	}

	for _, group := range file.Comments {
		text := strings.TrimSpace(group.Text())
		if text == "" || license(text) {
			continue
		}
		corpus.add(name, fset.Position(group.Pos()).Line, text, false)
	}
}

func generated(file *ast.File) bool {
	for _, group := range file.Comments {
		for _, line := range group.List {
			if strings.HasPrefix(line.Text, "// Code generated ") && strings.HasSuffix(line.Text, " DO NOT EDIT.") {
				return true
			}
		}
	}
	return false
}

func license(text string) bool {
	return strings.HasPrefix(text, "Copyright ") || strings.HasPrefix(text, "Use of this source code")
}
