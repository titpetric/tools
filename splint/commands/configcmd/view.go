package configcmd

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	boxTopLeft     = "╭"
	boxTopRight    = "╮"
	boxBottomLeft  = "╰"
	boxBottomRight = "╯"
	boxHorizontal  = "─"
	boxVertical    = "│"
	boxTeeRight    = "├"
	boxTeeLeft     = "┤"
)

const (
	styleReset    = "\033[0m"
	styleFrame    = "\033[38;5;238m"
	styleHeading  = "\033[1;38;5;220m"
	styleLabel    = "\033[38;5;146m"
	styleValue    = "\033[38;5;114m"
	styleSelected = "\033[1;38;5;220m"
	styleHelp     = "\033[38;5;245m"
	styleAlert    = "\033[38;5;214m"
	styleDim      = "\033[38;5;238m"
)

const (
	maxFormWidth  = 110
	columnGap     = 2
	minValueWidth = 16
	maxValueWidth = 28
	minDescWidth  = 24
	chromeRows    = 4
)

const (
	markerOn      = "› "
	markerOff     = "  "
	expandedMark  = "▾ "
	collapsedMark = "▸ "
	checkOn       = "[x] Enabled"
	checkOff      = "[ ] Disabled"
	caretGlyph    = "▏"
	listEmpty     = "(none)"
	buttonSave    = "[ Save ]"
	buttonDiscard = "[ Discard ]"
)

func (m model) View() tea.View {
	return tea.NewView(strings.TrimSuffix(m.render(), "\n"))
}

type layout struct {
	label int
	value int
	desc  int
}

func (l layout) inner() int {
	return l.label + columnGap + l.value + columnGap + l.desc
}

func (m model) layout() layout {
	var l layout
	for i, f := range m.fields {
		l.label = max(l.label, ansi.StringWidth(markerOff+f.title))
		l.value = max(l.value, ansi.StringWidth(valueText(f, m.state[i])))
		l.desc = max(l.desc, ansi.StringWidth(f.help))
		for _, desc := range f.enumDesc {
			l.desc = max(l.desc, ansi.StringWidth(desc))
		}
	}
	l.label = max(l.label, ansi.StringWidth(markerOff+buttonDiscard))
	l.value = min(max(l.value, minValueWidth), maxValueWidth)

	width := m.width
	if width <= 0 {
		width = 80
	}
	budget := min(width, maxFormWidth) - 4
	l.value = min(l.value, max(budget-l.label-minDescWidth-2*columnGap, minValueWidth))
	l.desc = max(min(l.desc, budget-l.label-l.value-2*columnGap), 0)
	return l
}

func (m model) render() string {
	l := m.layout()

	var b strings.Builder
	b.WriteString(topBorder(l))
	for _, line := range m.body(l) {
		b.WriteString(styleFrame + boxVertical + styleReset + " " + line + " " +
			styleFrame + boxVertical + styleReset + "\n")
	}
	b.WriteString(splitBorder(l))
	b.WriteString(legendLine(m, l))
	b.WriteString(bottomBorder(m, l))
	return b.String()
}

func (m model) body(l layout) []string {
	from := min(m.offset, len(m.rows))
	to := min(from+m.visibleRows(), len(m.rows))

	var lines []string
	for _, r := range m.rows[from:to] {
		switch {
		case r.section >= 0:
			lines = append(lines, m.sectionLine(r.section, l.inner()))
		case r.button != 0:
			lines = append(lines, m.buttonLine(r.button, l.inner()))
		default:
			lines = append(lines, m.settingLine(r.field, l))
		}
	}
	return lines
}

func (m model) sectionLine(index, width int) string {
	group := m.groups[index]
	marker := expandedMark
	if m.collapsed[group.title] {
		marker = collapsedMark
	}
	style := styleHeading
	if m.rows[m.cursor].section == index {
		style = styleSelected
	}
	return style + truncPad(marker+group.title, width) + styleReset
}

func (m model) settingLine(index int, l layout) string {
	f := m.fields[index]
	focused := m.onField() && m.rows[m.cursor].field == index

	labelStyle, marker := styleLabel, markerOff
	if focused {
		labelStyle, marker = styleSelected, markerOn
	}
	return labelStyle + truncPad(marker+f.title, l.label) + styleReset +
		strings.Repeat(" ", columnGap) +
		m.valueCell(index, l.value) +
		strings.Repeat(" ", columnGap) +
		styleHelp + fit(m.helpText(index), l.desc) + styleReset
}

func (m model) helpText(index int) string {
	f := m.fields[index]
	if f.kind == kindEnum {
		if desc, known := f.enumDesc[m.state[index].text]; known {
			return desc
		}
	}
	return f.help
}

func (m model) valueCell(index, width int) string {
	f, v := m.fields[index], m.state[index]
	focused := m.onField() && m.rows[m.cursor].field == index

	if focused && f.isList() {
		return styleSelected + caretText(v.text, m.caret, width) + styleReset
	}

	style := styleValue
	switch {
	case focused:
		style = styleSelected
	case v.text == "" && f.kind != kindBool:
		style = styleDim
	}
	return style + fit(valueText(f, v), width) + styleReset
}

func valueText(f field, v value) string {
	if f.kind == kindBool {
		if v.flag {
			return checkOn
		}
		return checkOff
	}
	if v.text == "" {
		return listEmpty
	}
	return v.text
}

func caretText(text string, caret, width int) string {
	runes := []rune(text)
	caret = min(max(caret, 0), len(runes))

	start := max(caret-(width-1), 0)
	end := min(start+width-1, len(runes))

	return pad(string(runes[start:caret])+styleSelected+caretGlyph+styleValue+
		string(runes[caret:end]), width)
}

func (m model) buttonLine(button, width int) string {
	label, style := buttonSave, styleValue
	if button == 2 {
		label, style = buttonDiscard, styleLabel
	}
	if button == 1 && !m.dirty() {
		style = styleDim
	}

	text := style + markerOff + label + styleReset
	if m.onButton() == button {
		text = styleSelected + markerOn + label + styleReset
	}
	return truncPad(text, width)
}

func (m model) legend() string {
	r := m.rows[m.cursor]
	switch {
	case r.button == 1:
		return "ENTER Save   ESC Close"
	case r.button == 2:
		return "ENTER Discard   ESC Close"
	case r.section >= 0:
		return "↑↓ Move   ←→ Collapse   ENTER Toggle   F10 Save"
	case m.fields[r.field].kind == kindBool:
		return "↑↓ Move   SPACE Toggle   F10 Save   ESC Discard"
	case m.fields[r.field].kind == kindEnum:
		return "↑↓ Move   ←→ Cycle   F10 Save   ESC Discard"
	default:
		return "↑↓ Move   Type to edit   F10 Save   ESC Discard"
	}
}

func legendLine(m model, l layout) string {
	text, style := m.legend(), styleHelp
	if m.status != "" {
		text, style = m.status, styleAlert
	}
	return styleFrame + boxVertical + styleReset + " " +
		style + truncPad(text, l.inner()) + styleReset + " " +
		styleFrame + boxVertical + styleReset + "\n"
}

func topBorder(l layout) string {
	return styleFrame + boxTopLeft + caption("splint config", l.inner()+2, styleHeading) +
		styleFrame + boxTopRight + styleReset + "\n"
}

func splitBorder(l layout) string {
	return styleFrame + boxTeeRight + strings.Repeat(boxHorizontal, l.inner()+2) +
		boxTeeLeft + styleReset + "\n"
}

func bottomBorder(m model, l layout) string {
	return styleFrame + boxBottomLeft + caption(m.path, l.inner()+2, styleDim) +
		styleFrame + boxBottomRight + styleReset + "\n"
}

func caption(text string, width int, style string) string {
	text = " " + ansi.Truncate(text, max(width-3, 0), "") + " "
	rule := width - 1 - ansi.StringWidth(text)
	return styleFrame + boxHorizontal + style + text +
		styleFrame + strings.Repeat(boxHorizontal, max(rule, 0))
}

func pad(text string, width int) string {
	gap := width - ansi.StringWidth(text)
	if gap <= 0 {
		return text
	}
	return text + strings.Repeat(" ", gap)
}

func truncPad(text string, width int) string {
	if ansi.StringWidth(text) > width {
		return ansi.Truncate(text, width, "")
	}
	return pad(text, width)
}

func fit(text string, width int) string {
	if ansi.StringWidth(text) > width {
		return pad(ansi.Truncate(text, width, "…"), width)
	}
	return pad(text, width)
}
