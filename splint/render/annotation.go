package render

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/titpetric/tools/splint/model"
	"github.com/titpetric/tools/splint/report"
)

func Annotations(w io.Writer, found *report.Report) error {
	if found.Len() == 0 {
		_, err := io.WriteString(w, empty(found)+"\n")
		return err
	}

	for _, issue := range found.Issues {
		if _, err := io.WriteString(w, Annotation(issue)+"\n"); err != nil {
			return err
		}
	}

	return nil
}

func Annotation(issue model.Issue) string {
	properties := []string{"file=" + escapeProperty(issue.Position.Path())}

	if issue.Position.Line > 0 {
		properties = append(properties, "line="+strconv.Itoa(issue.Position.Line))
		if end := issue.Position.Block(); end > issue.Position.Line {
			properties = append(properties, "endLine="+strconv.Itoa(end))
		}
	}
	if rule := issue.RuleName(); rule != "" {
		properties = append(properties, "title="+escapeProperty(rule))
	}

	message := issue.Message
	if issue.Symbol != "" {
		message = issue.Symbol + " - " + message
	}

	return fmt.Sprintf("::%s %s::%s", annotationKind(issue.Severity),
		strings.Join(properties, ","), escapeData(message))
}

func annotationKind(severity model.Severity) string {
	switch {
	case severity >= model.SeverityError:
		return "error"
	case severity >= model.SeverityWarn:
		return "warning"
	}
	return "notice"
}

func escapeData(value string) string {
	return strings.NewReplacer(
		"%", "%25",
		"\r", "%0D",
		"\n", "%0A",
	).Replace(value)
}

func escapeProperty(value string) string {
	return strings.NewReplacer(
		"%", "%25",
		"\r", "%0D",
		"\n", "%0A",
		":", "%3A",
		",", "%2C",
	).Replace(value)
}
