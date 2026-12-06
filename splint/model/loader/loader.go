package loader

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"

	"github.com/titpetric/tools/splint/model"
)

type Format string

const (
	FormatJSON Format = "json"
	FormatYAML Format = "yaml"
)

func FormatOf(filename string) Format {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".yml", ".yaml":
		return FormatYAML
	default:
		return FormatJSON
	}
}

func Load(filename string) (*model.DocumentRoot, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return Decode(data, FormatOf(filename))
}

func Decode(data []byte, format Format) (*model.DocumentRoot, error) {
	unmarshal := json.Unmarshal
	if format == FormatYAML {
		unmarshal = yaml.Unmarshal
	}

	var doc model.DocumentRoot
	if err := unmarshal(data, &doc); err == nil && doc.SchemaVersion > 0 {
		return fill(&doc), nil
	}

	var packages model.DefinitionList
	if err := unmarshal(data, &packages); err != nil {
		return nil, fmt.Errorf("read document: %w", err)
	}

	doc = model.DocumentRoot{SchemaVersion: model.SchemaVersion, Packages: packages}
	for _, def := range packages {
		doc.AddModule(def.Module)
	}
	return fill(&doc), nil
}

func Save(filename string, doc *model.DocumentRoot) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return Write(file, doc, FormatOf(filename))
}

func Write(w io.Writer, doc *model.DocumentRoot, format Format) error {
	if format == FormatYAML {
		encoder := yaml.NewEncoder(w)
		defer encoder.Close()
		return encoder.Encode(doc)
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(doc)
}

func fill(doc *model.DocumentRoot) *model.DocumentRoot {
	for _, def := range doc.Packages {
		def.Fill()
	}
	return doc
}
