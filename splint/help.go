package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/pflag"
)

const (
	helpReset   = "\033[0m"
	helpSection = "\033[1;38;5;220m"
	helpName    = "\033[38;5;72m"
	helpDim     = "\033[38;5;245m"
)

type spec struct {
	Name    string
	Tagline string

	Usage       []string
	Description string

	Commands []command

	Flags *pflag.FlagSet

	Examples []example
	Notes    string
}

type command struct {
	Name  string
	About string
}

type example struct {
	Command string
	About   string
}

type flagDoc struct {
	Name        string
	Shorthand   string
	Placeholder string
	Default     string
	About       string
}

func writeHelp(w io.Writer, s spec) error {
	if isTerminal(w) {
		return helpTerminal(w, s)
	}
	return helpMarkdown(w, s)
}

func helpTerminal(w io.Writer, s spec) error {
	out := &strings.Builder{}

	fmt.Fprintf(out, "%s%s%s - %s\n", helpSection, s.Name, helpReset, s.Tagline)

	if len(s.Usage) > 0 {
		fmt.Fprintf(out, "\n%sUsage:%s\n", helpSection, helpReset)
		for _, line := range s.Usage {
			fmt.Fprintf(out, "  %s\n", line)
		}
	}

	if s.Description != "" {
		fmt.Fprintf(out, "\n%s\n", strings.TrimSpace(s.Description))
	}

	if len(s.Commands) > 0 {
		fmt.Fprintf(out, "\n%sCommands:%s\n", helpSection, helpReset)
		width := 0
		for _, one := range s.Commands {
			width = max(width, len(one.Name))
		}
		for _, one := range s.Commands {
			fmt.Fprintf(out, "  %s%s%s%s  %s\n", helpName, one.Name, helpReset,
				strings.Repeat(" ", width-len(one.Name)), one.About)
		}
	}

	if docs := flagDocs(s.Flags); len(docs) > 0 {
		fmt.Fprintf(out, "\n%sFlags:%s\n", helpSection, helpReset)
		width := 0
		for _, one := range docs {
			width = max(width, len(one.spelled()))
		}
		for _, one := range docs {
			fmt.Fprintf(out, "  %s%s%s%s  %s", helpName, one.spelled(), helpReset,
				strings.Repeat(" ", width-len(one.spelled())), one.About)
			if one.Default != "" {
				fmt.Fprintf(out, " %s(default %s)%s", helpDim, one.Default, helpReset)
			}
			fmt.Fprintln(out)
		}
	}

	if len(s.Examples) > 0 {
		fmt.Fprintf(out, "\n%sExamples:%s\n", helpSection, helpReset)
		for _, one := range s.Examples {
			fmt.Fprintf(out, "  %s%s%s\n      %s\n", helpName, one.Command, helpReset, one.About)
		}
	}

	if s.Notes != "" {
		fmt.Fprintf(out, "\n%s\n", strings.TrimSpace(s.Notes))
	}

	_, err := io.WriteString(w, out.String())
	return err
}

func helpMarkdown(w io.Writer, s spec) error {
	out := &strings.Builder{}

	fmt.Fprintf(out, "# %s\n\n%s\n", s.Name, s.Tagline)

	if len(s.Usage) > 0 {
		fmt.Fprintf(out, "\n## Usage\n\n```\n%s\n```\n", strings.Join(s.Usage, "\n"))
	}

	if s.Description != "" {
		fmt.Fprintf(out, "\n%s\n", strings.TrimSpace(s.Description))
	}

	if len(s.Commands) > 0 {
		fmt.Fprint(out, "\n## Commands\n\n| Command | What it does |\n|---|---|\n")
		for _, one := range s.Commands {
			fmt.Fprintf(out, "| `%s` | %s |\n", one.Name, one.About)
		}
	}

	if docs := flagDocs(s.Flags); len(docs) > 0 {
		fmt.Fprint(out, "\n## Flags\n\n| Flag | Default | What it does |\n|---|---|---|\n")
		for _, one := range docs {
			fmt.Fprintf(out, "| `%s` | %s | %s |\n", one.spelled(), code(one.Default), one.About)
		}
	}

	if len(s.Examples) > 0 {
		fmt.Fprint(out, "\n## Examples\n")
		for _, one := range s.Examples {
			fmt.Fprintf(out, "\n```\n%s\n```\n\n%s\n", one.Command, one.About)
		}
	}

	if s.Notes != "" {
		fmt.Fprintf(out, "\n%s\n", strings.TrimSpace(s.Notes))
	}

	_, err := io.WriteString(w, out.String())
	return err
}

func (f flagDoc) spelled() string {
	name := "--" + f.Name
	if f.Shorthand != "" && f.Shorthand != f.Name {
		name = "-" + f.Shorthand + ", " + name
	}
	if f.Placeholder == "" {
		return name
	}
	return name + " " + f.Placeholder
}

func flagDocs(fs *pflag.FlagSet) []flagDoc {
	if fs == nil {
		return nil
	}

	var out []flagDoc
	fs.VisitAll(func(one *pflag.Flag) {
		placeholder, about := pflag.UnquoteUsage(one)

		value := one.DefValue
		switch value {
		case "", "false", "0":
			value = ""
		}

		out = append(out, flagDoc{
			Name:        one.Name,
			Shorthand:   one.Shorthand,
			Placeholder: placeholder,
			Default:     value,
			About:       about,
		})
	})

	return out
}

func code(value string) string {
	if value == "" {
		return ""
	}
	return "`" + value + "`"
}

func isTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok || os.Getenv("TERM") == "dumb" {
		return false
	}

	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
