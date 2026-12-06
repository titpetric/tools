package render

import (
	"strings"

	"github.com/titpetric/tools/splint/model"
)

func Line(issue model.Issue) string {
	return compose(issue, false)
}

func compose(issue model.Issue, colour bool) string {
	paintIf := func(value, color string) string {
		if !colour {
			return value
		}
		return paint(value, color)
	}

	parts := []string{
		paintIf(severityName(issue.Severity), severityColor(issue.Severity)),
		paintIf(issue.Position.Ref(), colorTeal),
		paintIf(issue.RuleName(), colorGrey),
	}

	message := issue.Message
	if issue.Symbol != "" {
		message = paintIf(issue.Symbol, colorSymbol) + " - " + message
	}

	return strings.Join(append(parts, message), ": ")
}
