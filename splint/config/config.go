package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/goccy/go-yaml"

	"github.com/titpetric/tools/splint/comments"
	"github.com/titpetric/tools/splint/importfmt"
	"github.com/titpetric/tools/splint/linters/filecheck"
	"github.com/titpetric/tools/splint/linters/importpolicy"
	"github.com/titpetric/tools/splint/linters/imports"
	"github.com/titpetric/tools/splint/pathmatch"
)

const Filename = ".splint.yml"

type Config struct {
	Imports Imports `yaml:"imports"`

	Filecheck Filecheck `yaml:"filecheck"`

	Godoc Godoc `yaml:"godoc"`

	Pairing Pairing `yaml:"pairing"`

	Integration Integration `yaml:"integration"`

	Markdown Markdown `yaml:"markdown"`

	ImportPolicy ImportPolicy `yaml:"importpolicy"`

	Comments Comments `yaml:"comments"`
}

type Markdown struct {
	SoftWraps bool `yaml:"soft-wraps"`
}

type ImportPolicy struct {
	Allow []string `yaml:"allow,omitempty"`

	Deny []DenyEntry `yaml:"deny,omitempty"`
}

type DenyEntry struct {
	Prefix string `yaml:"prefix"`

	Replacement string `yaml:"replacement,omitempty"`
}

type Integration struct {
	Enabled bool `yaml:"enabled"`

	Tag string `yaml:"tag,omitempty"`

	Storage []string `yaml:"storage,omitempty"`

	Depth int `yaml:"depth,omitempty"`
}

type Imports struct {
	Order []string `yaml:"order,omitempty"`

	Company []string `yaml:"company,omitempty"`

	Project string `yaml:"project,omitempty"`

	SetAlias *bool `yaml:"set-alias,omitempty"`

	Aliases map[string]string `yaml:"aliases,omitempty"`

	Pollution Pollution `yaml:"pollution"`
}

type Pollution struct {
	PerPackage int `yaml:"per-package"`

	FileShare float64 `yaml:"file-share"`

	IncludeTests *bool `yaml:"include-tests"`

	Ignore []string `yaml:"ignore"`
}

type Filecheck struct {
	MaxLines int `yaml:"max-lines"`

	Allow []FileAllowance `yaml:"allow,omitempty"`
}

type Godoc struct {
	Brevity bool `yaml:"brevity"`
}

type Comments struct {
	Exported string `yaml:"exported,omitempty"`

	Unexported string `yaml:"unexported,omitempty"`

	Tests bool `yaml:"tests,omitempty"`
}

func (c Comments) Policy() comments.Policy {
	policy := comments.Policy{
		Exported:   comments.Exported(c.Exported),
		Unexported: comments.Unexported(c.Unexported),
		Tests:      c.Tests,
	}
	policy.Defaults()
	return policy
}

type Pairing struct {
	Allow []string `yaml:"allow,omitempty"`
}

type FileAllowance struct {
	Path string `yaml:"path"`

	MaxLines int `yaml:"max-lines"`
}

func Default() *Config {
	yes := true
	return &Config{
		Imports: Imports{
			Order:     append([]string(nil), importfmt.DefaultOrder...),
			SetAlias:  &yes,
			Pollution: Pollution{PerPackage: 2, FileShare: 0.5, IncludeTests: &yes, Ignore: slices.Clone(imports.DefaultIgnore)},
		},
		Filecheck: Filecheck{MaxLines: filecheck.DefaultMaxLines},
		Comments: Comments{
			Exported:   string(comments.ExportedGodoc),
			Unexported: string(comments.UnexportedKeep),
		},
	}
}

func Path(dir string) string {
	return filepath.Join(dir, Filename)
}

func Load(dir string) (*Config, error) {
	cfg := Default()

	path := Path(dir)

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if len(cfg.Imports.Order) == 0 {
		cfg.Imports.Order = append([]string(nil), importfmt.DefaultOrder...)
	}

	if err := cfg.Filecheck.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := cfg.Pairing.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := cfg.Comments.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return cfg, nil
}

func (p Pairing) validate() error {
	for index, path := range p.Allow {
		if path == "" {
			return fmt.Errorf("pairing.allow[%d] names no path", index)
		}
	}
	return nil
}

func (c *Comments) validate() error {
	policy := c.Policy()
	if err := policy.Validate(); err != nil {
		return err
	}
	c.Exported = string(policy.Exported)
	c.Unexported = string(policy.Unexported)
	return nil
}

func (f Filecheck) validate() error {
	if f.MaxLines < 0 {
		return fmt.Errorf("filecheck.max-lines is %d, which is not a number of lines", f.MaxLines)
	}

	for index, entry := range f.Allow {
		if entry.Path == "" {
			return fmt.Errorf("filecheck.allow[%d] names no path", index)
		}
		if err := pathmatch.Valid(entry.Path); err != nil {
			return fmt.Errorf("filecheck.allow[%d]: %q is not a path pattern: %w", index, entry.Path, err)
		}
		if entry.MaxLines < 0 {
			return fmt.Errorf("filecheck.allow[%d]: max-lines is %d, which is not a number of lines", index, entry.MaxLines)
		}
	}

	return nil
}

func (c *Config) ImportPolicyLists() ([]string, []importpolicy.Deny) {
	allow := slices.Clone(c.ImportPolicy.Allow)

	deny := make([]importpolicy.Deny, 0, len(c.ImportPolicy.Deny)+len(importpolicy.DefaultDenyList))
	for _, entry := range c.ImportPolicy.Deny {
		deny = append(deny, importpolicy.Deny{Prefix: entry.Prefix, Replacement: entry.Replacement})
	}
	return allow, append(deny, importpolicy.DefaultDenyList...)
}

func (c *Config) FilecheckAllowances() filecheck.Allowances {
	out := make(filecheck.Allowances, 0, len(c.Filecheck.Allow))
	for _, entry := range c.Filecheck.Allow {
		out = append(out, filecheck.Allowance{Path: entry.Path, MaxLines: entry.MaxLines})
	}
	return out
}

func (c *Config) ImportOptions(module string) importfmt.Options {
	project := c.Imports.Project
	if project == "" {
		project = module
	}

	return importfmt.Options{
		Order:    c.Imports.Order,
		Company:  c.Imports.Company,
		Project:  project,
		SetAlias: c.Imports.SetAlias == nil || *c.Imports.SetAlias,
	}
}

func (p Pollution) CountTests() bool {
	return p.IncludeTests == nil || *p.IncludeTests
}
