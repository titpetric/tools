package docs

import (
	"encoding/json"
	"io"
	"path"
	"strings"

	"github.com/titpetric/tools/splint/model"
)

const (
	FormatMarkdown = "markdown"
	FormatSpec     = "spec"
	FormatImports  = "imports"
	FormatPlantUML = "puml"
	FormatJSON     = "json"
	FormatConfig   = "config"
)

type Options struct {
	Format string

	Split  bool
	OutDir string

	StripPrefix []string

	Model bool

	Hide []string

	Root  string
	Title string

	Symbol string

	Verbose bool
}

func Write(w io.Writer, root *model.DocumentRoot, opts Options) error {
	defs := root.Packages

	if opts.Symbol != "" {
		return renderSymbol(w, root, opts)
	}

	if opts.Split {
		return renderSplit(defs, opts)
	}

	switch opts.Format {
	case FormatSpec:
		return renderSpec(w, opts, defs)
	case FormatImports:
		return renderImports(w, defs)
	case FormatJSON:
		return renderJSON(w, defs)
	case FormatPlantUML, "plantuml":
		return renderPlantUML(w, opts, defs)
	case FormatConfig:
		return renderConfig(w, opts, defs)
	default:
		if opts.Root != "" {
			return renderConfig(w, opts, defs)
		}
		return renderMarkdown(w, defs)
	}
}

func renderJSON(w io.Writer, defs model.DefinitionList) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(defs)
}

func skipDocs(def *model.Definition) bool {
	return def.Package.TestPackage || strings.HasSuffix(def.Package.Package, "_test")
}

func symbol(fn *model.Declaration) string {
	if fn.Receiver != "" {
		return "func (" + fn.Receiver + ") " + fn.Signature
	}
	return "func " + fn.Signature
}

func packageTitle(pkg model.Package) string {
	if pkg.Path == "." || pkg.Path == "" {
		return path.Base(pkg.ImportPath)
	}
	return pkg.Path
}
