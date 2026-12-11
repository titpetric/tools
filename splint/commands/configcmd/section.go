package configcmd

import (
	settings "github.com/titpetric/tools/splint/config"
)

type section struct {
	title  string
	fields []field
}

func sections() []section {
	return []section{
		{title: "Imports", fields: []field{
			listField("Order", "imports.order", "Import groups in the order a file writes them",
				func(c *settings.Config) []string { return c.Imports.Order },
				func(c *settings.Config, v []string) { c.Imports.Order = v }),
			listField("Company", "imports.company", "Path prefixes that form the company group",
				func(c *settings.Config) []string { return c.Imports.Company },
				func(c *settings.Config, v []string) { c.Imports.Company = v }),
			stringField("Project", "imports.project", "Module path heading the project group",
				func(c *settings.Config) string { return c.Imports.Project },
				func(c *settings.Config, v string) { c.Imports.Project = v }),
			boolPtrField("Set Alias", "imports.set-alias", "Alias an import ending in a major version",
				func(c *settings.Config) *bool { return c.Imports.SetAlias }, true,
				func(c *settings.Config, v *bool) { c.Imports.SetAlias = v }),
			mapField("Aliases", "imports.aliases", "Name=import/path for a name the tree cannot place",
				func(c *settings.Config) map[string]string { return c.Imports.Aliases },
				func(c *settings.Config, v map[string]string) { c.Imports.Aliases = v }),
			intField("Per Package", "imports.pollution.per-package", "Files of one package importing one dependency",
				func(c *settings.Config) int { return c.Imports.Pollution.PerPackage },
				func(c *settings.Config, v int) { c.Imports.Pollution.PerPackage = v }),
			floatField("File Share", "imports.pollution.file-share", "Share of the tree one dependency may reach",
				func(c *settings.Config) float64 { return c.Imports.Pollution.FileShare },
				func(c *settings.Config, v float64) { c.Imports.Pollution.FileShare = v }),
			boolPtrField("Include Tests", "imports.pollution.include-tests", "Count the test files",
				func(c *settings.Config) *bool { return c.Imports.Pollution.IncludeTests }, true,
				func(c *settings.Config, v *bool) { c.Imports.Pollution.IncludeTests = v }),
			listField("Ignore", "imports.pollution.ignore", "Dependencies the pollution rule never reports",
				func(c *settings.Config) []string { return c.Imports.Pollution.Ignore },
				func(c *settings.Config, v []string) { c.Imports.Pollution.Ignore = v }),
		}},
		{title: "Filecheck", fields: []field{
			intField("Max Lines", "filecheck.max-lines", "Lines of code a file may run to",
				func(c *settings.Config) int { return c.Filecheck.MaxLines },
				func(c *settings.Config, v int) { c.Filecheck.MaxLines = v }),
			allowanceField("Allow", "filecheck.allow", "Path=max-lines for a file over the ceiling",
				func(c *settings.Config) []settings.FileAllowance { return c.Filecheck.Allow },
				func(c *settings.Config, v []settings.FileAllowance) { c.Filecheck.Allow = v }),
		}},
		{title: "Godoc", fields: []field{
			boolField("Brevity", "godoc.brevity", "Cap a doc comment at one prose line",
				func(c *settings.Config) bool { return c.Godoc.Brevity },
				func(c *settings.Config, v bool) { c.Godoc.Brevity = v }),
		}},
		{title: "Pairing", fields: []field{
			listField("Allow", "pairing.allow", "Packages whose files need no test beside them",
				func(c *settings.Config) []string { return c.Pairing.Allow },
				func(c *settings.Config, v []string) { c.Pairing.Allow = v }),
		}},
		{title: "Integration", fields: []field{
			boolField("Enabled", "integration.enabled", "Run the integration linter",
				func(c *settings.Config) bool { return c.Integration.Enabled },
				func(c *settings.Config, v bool) { c.Integration.Enabled = v }),
			stringField("Tag", "integration.tag", "Build tag guarding the integration tests",
				func(c *settings.Config) string { return c.Integration.Tag },
				func(c *settings.Config, v string) { c.Integration.Tag = v }),
			listField("Storage", "integration.storage", "Import paths whose constructors open real storage",
				func(c *settings.Config) []string { return c.Integration.Storage },
				func(c *settings.Config, v []string) { c.Integration.Storage = v }),
			intField("Depth", "integration.depth", "Calls into the module before a test crosses",
				func(c *settings.Config) int { return c.Integration.Depth },
				func(c *settings.Config, v int) { c.Integration.Depth = v }),
		}},
		{title: "Markdown", fields: []field{
			boolField("Soft Wraps", "markdown.soft-wraps", "Keep the line breaks inside a paragraph",
				func(c *settings.Config) bool { return c.Markdown.SoftWraps },
				func(c *settings.Config, v bool) { c.Markdown.SoftWraps = v }),
		}},
		{title: "Import Policy", fields: []field{
			listField("Allow", "importpolicy.allow", "Import paths the deny list does not reach",
				func(c *settings.Config) []string { return c.ImportPolicy.Allow },
				func(c *settings.Config, v []string) { c.ImportPolicy.Allow = v }),
			denyField("Deny", "importpolicy.deny", "Prefix or prefix=replacement the tree refuses",
				func(c *settings.Config) []settings.DenyEntry { return c.ImportPolicy.Deny },
				func(c *settings.Config, v []settings.DenyEntry) { c.ImportPolicy.Deny = v }),
		}},
		{title: "Comments", fields: []field{
			enumField("Exported", "comments.exported", "unset, godoc, none or markdown",
				[]string{"", "godoc", "none", "markdown"},
				map[string]string{
					"":         "Leave exported comments alone",
					"godoc":    "Opens on the symbol, one line",
					"none":     "No comment; delete them all",
					"markdown": "Canonical markdown only",
				},
				func(c *settings.Config) string { return c.Comments.Exported },
				func(c *settings.Config, v string) { c.Comments.Exported = v }),
			enumField("Unexported", "comments.unexported", "unset, keep, one-line or delete",
				[]string{"", "keep", "one-line", "delete"},
				map[string]string{
					"":         "Leave unexported comments alone",
					"keep":     "Leave unexported comments",
					"one-line": "Keep the first prose line",
					"delete":   "Delete the function comment",
				},
				func(c *settings.Config) string { return c.Comments.Unexported },
				func(c *settings.Config, v string) { c.Comments.Unexported = v }),
			enumField("Test Files", "comments.test-files", "unset, keep or none",
				[]string{"", "keep", "none"},
				map[string]string{
					"":     "Leave test comments alone",
					"keep": "Leave test comments alone",
					"none": "No comment in a test file",
				},
				func(c *settings.Config) string { return c.Comments.TestFiles },
				func(c *settings.Config, v string) { c.Comments.TestFiles = v }),
			boolField("Tests", "comments.tests", "Cover tests and benchmarks",
				func(c *settings.Config) bool { return c.Comments.Tests },
				func(c *settings.Config, v bool) { c.Comments.Tests = v }),
		}},
	}
}
