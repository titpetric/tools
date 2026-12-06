package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/report"
)

func MarkdownTable(header []string, rows [][]string) string {
	widths := make([]int, len(header))
	for i, cell := range header {
		widths[i] = len(cell)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) {
				widths[i] = max(widths[i], len(cell))
			}
		}
	}

	var out strings.Builder
	out.WriteString(markdownRow(header, widths))

	rule := make([]string, len(widths))
	for i, width := range widths {
		rule[i] = strings.Repeat("-", width+2)
	}
	out.WriteString("|" + strings.Join(rule, "|") + "|\n")

	for _, cells := range rows {
		out.WriteString(markdownRow(cells, widths))
	}

	return out.String()
}

func markdownRow(cells []string, widths []int) string {
	var out strings.Builder
	out.WriteString("|")

	for i, width := range widths {
		cell := ""
		if i < len(cells) {
			cell = cells[i]
		}
		out.WriteString(" " + cell + strings.Repeat(" ", width-len(cell)) + " |")
	}

	out.WriteString("\n")
	return out.String()
}

func escape(cell string) string {
	cell = strings.ReplaceAll(cell, "|", "\\|")
	return strings.ReplaceAll(cell, "\n", " ")
}

func summary(report *report.Report) string {
	return fmt.Sprintf("%s from %s.",
		plural(report.Len(), "issue", "issues"),
		plural(len(report.Linters), "linter", "linters"))
}

func empty(report *report.Report) string {
	if len(report.Linters) == 0 {
		return "No linters ran."
	}
	return fmt.Sprintf("No issues. %s found nothing.", strings.Join(report.Linters, ", "))
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func severityName(severity model.Severity) string {
	return severity.String()
}

func MarkdownStats(w io.Writer, reports []model.LintReport) error {
	first := true

	for _, one := range reports {
		for _, stats := range statisticsOf(one) {
			if !first {
				if _, err := fmt.Fprintln(w); err != nil {
					return err
				}
			}
			first = false

			if stats.Header != "" {
				if _, err := fmt.Fprintf(w, "%s\n\n", stats.Header); err != nil {
					return err
				}
			}

			rows := make([][]string, 0, len(stats.Rows))
			for _, cells := range stats.Rows {
				escaped := make([]string, len(cells))
				for i, cell := range cells {
					escaped[i] = escape(cell)
				}
				rows = append(rows, escaped)
			}
			if _, err := io.WriteString(w, MarkdownTable(stats.Labels, rows)); err != nil {
				return err
			}

			if stats.Footer != "" {
				if _, err := fmt.Fprintf(w, "\n%s\n", stats.Footer); err != nil {
					return err
				}
			}
		}
	}

	if first {
		_, err := fmt.Fprintln(w, "No linter reported any statistics.")
		return err
	}

	return nil
}
