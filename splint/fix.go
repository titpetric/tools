package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/titpetric/tools/splint/commands/fix"
	settings "github.com/titpetric/tools/splint/config"
	"github.com/titpetric/tools/splint/importfmt"
	"github.com/titpetric/tools/splint/linters/coverage"
	"github.com/titpetric/tools/splint/linters/filecheck"
	"github.com/titpetric/tools/splint/linters/godoc"
	"github.com/titpetric/tools/splint/linters/importpolicy"
	"github.com/titpetric/tools/splint/linters/imports"
	"github.com/titpetric/tools/splint/linters/integration"
	"github.com/titpetric/tools/splint/linters/pairing"
	"github.com/titpetric/tools/splint/linters/prose"
	"github.com/titpetric/tools/splint/mdfmt"
	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/parsers/simpleparser"
)

func runFix(ctx context.Context, cfg *config, w io.Writer) (int, error) {
	if cfg.markdownOnly {
		return fixMarkdownOnly(w, cfg)
	}

	root, err := document(ctx, forFixing(cfg))
	if err != nil {
		return 0, err
	}

	plan, err := planFor(root, cfg)
	if err != nil {
		return 0, err
	}

	rewritten, formatted, err := fix.Apply(plan)
	if err != nil {
		return 0, err
	}

	markdown, alone, err := fixMarkdown(cfg)
	if err != nil {
		return 0, err
	}
	formatted = append(formatted, markdown...)
	for _, name := range alone {
		fmt.Fprintf(w, "left alone: %s - %s\n", name, mdfmt.ErrCodeSpan)
	}

	imports := 0
	for _, file := range plan.Files {
		if len(file.Edits) > 0 && slices.Contains(rewritten, file.Name) {
			imports++
		}
	}
	if err := settings.AddFixed(imports); err != nil {
		fmt.Fprintf(w, "the rewrite is done and the count is not recorded: %v\n", err)
	}

	return len(rewritten) + len(formatted), writeFixed(w, plan, rewritten, formatted)
}

func fixMarkdownOnly(w io.Writer, cfg *config) (int, error) {
	changed, alone, err := fixMarkdown(cfg)
	if err != nil {
		return 0, err
	}

	for _, name := range changed {
		if _, err := fmt.Fprintln(w, "formatted:", name); err != nil {
			return 0, err
		}
	}
	for _, name := range alone {
		if _, err := fmt.Fprintf(w, "left alone: %s - %s\n", name, mdfmt.ErrCodeSpan); err != nil {
			return 0, err
		}
	}

	_, err = fmt.Fprintf(w, "%s formatted, %d left alone.\n", count(len(changed), "file"), len(alone))
	return len(changed), err
}

func fixMarkdown(cfg *config) (changed, alone []string, err error) {
	rules, err := settings.Load(cfg.options.SourcePath)
	if err != nil {
		return nil, nil, err
	}

	files, err := mdfmt.Files(cfg.options.SourcePath, cfg.options.Recursive())
	if err != nil {
		return nil, nil, err
	}

	opts := mdfmt.Options{SoftWraps: rules.Markdown.SoftWraps}

	for _, path := range files {
		moved, err := mdfmt.FormatFile(opts, path)
		switch {
		case errors.Is(err, mdfmt.ErrCodeSpan):
			alone = append(alone, path)
		case err != nil:
			return nil, nil, err
		case moved:
			changed = append(changed, path)
		}
	}

	return changed, alone, nil
}

func forFixing(cfg *config) *config {
	if cfg.parserNamed {
		return cfg
	}

	quick := *cfg
	quick.parser = simpleparser.ParserName
	return &quick
}

func planFor(root *model.DocumentRoot, cfg *config) (*fix.Plan, error) {
	rules, err := settings.Load(cfg.options.SourcePath)
	if err != nil {
		return nil, err
	}

	options := rules.ImportOptions(importfmt.Project(root))
	plan := fix.Build(root, options, rules.Imports.Aliases)
	plan.AddComments(root, rules.Comments.Policy())
	return plan, nil
}

func writeFixed(w io.Writer, plan *fix.Plan, rewritten, formatted []string) error {
	for _, name := range rewritten {
		if _, err := fmt.Fprintln(w, "fixed:", name); err != nil {
			return err
		}
	}

	for _, name := range formatted {
		if _, err := fmt.Fprintln(w, "formatted:", name); err != nil {
			return err
		}
	}

	for _, skip := range plan.Skipped {
		if len(skip.Unresolved) == 0 {
			if _, err := fmt.Fprintln(w, "left alone:", skip.Name, "- a name in it does not resolve"); err != nil {
				return err
			}
			continue
		}
		for _, unresolved := range skip.Unresolved {
			if _, err := fmt.Fprintf(w, "left alone: %s - %s\n", skip.Name, unresolved.Message()); err != nil {
				return err
			}
		}
	}

	_, err := fmt.Fprintf(w, "%s rewritten, %s formatted, %d left alone.\n",
		count(len(rewritten), "file"), count(len(formatted), "file"), len(plan.Skipped))
	return err
}

func count(n int, thing string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, thing)
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

func configure(selected []model.Linter, cfg *config, root *model.DocumentRoot) error {
	rules, err := settings.Load(cfg.options.SourcePath)
	if err != nil {
		return err
	}

	for _, linter := range selected {
		switch rule := linter.(type) {
		case *imports.Linter:
			rule.Options = rules.ImportOptions(importfmt.Project(root))
			rule.Aliases = rules.Imports.Aliases
			rule.Pollution = imports.Pollution{
				PerPackage: rules.Imports.Pollution.PerPackage,
				FileShare:  rules.Imports.Pollution.FileShare,
				Tests:      rules.Imports.Pollution.CountTests(),
				Ignore:     rules.Imports.Pollution.Ignore,
			}
		case *godoc.Linter:
			policy := rules.Comments.Policy()
			policy.Defaults()
			rule.Brevity = rules.Godoc.Brevity || policy.OneLine()
			rule.Comments = policy
		case *filecheck.Linter:
			rule.MaxLines = rules.Filecheck.MaxLines
			rule.Allow = rules.FilecheckAllowances()
		case *importpolicy.Linter:
			rule.AllowList, rule.DenyList = rules.ImportPolicyLists()
		case *pairing.Linter:
			if rules.Integration.Tag != "" {
				rule.Tag = rules.Integration.Tag
			}
			rule.Allow = rules.Pairing.Allow
		case *coverage.Linter:
			if rules.Integration.Tag != "" {
				rule.Tag = rules.Integration.Tag
			}
		case *integration.Linter:
			rule.Enabled = rules.Integration.Enabled || slices.Contains(cfg.linters, integration.Name)
			if rules.Integration.Tag != "" {
				rule.Tag = rules.Integration.Tag
			}
			rule.Storage = rules.Integration.Storage
			if rules.Integration.Depth > 0 {
				rule.Depth = rules.Integration.Depth
			}
		case *prose.Linter:
			rule.Configure(prose.Options{Baseline: goroot()})
		}
	}

	return nil
}

func goroot() string {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return ""
	}

	root := strings.TrimSpace(string(out))
	if root == "" {
		return ""
	}
	return filepath.Join(root, "src")
}
