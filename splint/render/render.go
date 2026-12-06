package render

import (
	"io"
	"os"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/report"
)

func Issues(w io.Writer, found *report.Report) error {
	if !IsTerminal(w) {
		return Annotations(w, found)
	}

	if found.Len() == 0 {
		_, err := writeLine(w, empty(found), colorGrey, true)
		return err
	}

	if _, err := writeLine(w, summary(found), colorGrey, true); err != nil {
		return err
	}
	if err := Summary(w, found); err != nil {
		return err
	}
	if _, err := io.WriteString(w, "\n"); err != nil {
		return err
	}

	for _, issue := range found.Issues {
		if _, err := io.WriteString(w, compose(issue, true)+"\n"); err != nil {
			return err
		}
	}

	return nil
}

func Stats(w io.Writer, reports []model.LintReport) error {
	if IsTerminal(w) {
		return TerminalStats(w, reports)
	}
	return MarkdownStats(w, reports)
}

func writeLine(w io.Writer, text, color string, colour bool) (int, error) {
	if colour {
		text = paint(text, color)
	}
	return io.WriteString(w, text+"\n")
}

func IsTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok || os.Getenv("TERM") == "dumb" {
		return false
	}

	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
