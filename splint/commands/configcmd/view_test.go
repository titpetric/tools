package configcmd

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	settings "github.com/titpetric/tools/splint/config"
)

func TestView(t *testing.T) {
	m := newModel(settings.Default(), t.TempDir(), "/tmp/app/.splint.yml", nil)
	m.height = 100
	out := m.render()

	assert.Contains(t, out, "splint config")
	assert.Contains(t, out, "Comments")
	assert.Contains(t, out, "Exported")
	assert.Contains(t, out, "Leave exported comments alone")
	assert.Contains(t, out, "╭")
	assert.Contains(t, out, "╰")
	assert.Contains(t, out, "\033[")
}

func TestViewEnumDescription(t *testing.T) {
	m := newModel(settings.Default(), t.TempDir(), ".splint.yml", nil)
	m.height = 100
	m.focusField(fieldIndex(t, m, "comments.exported"))
	m, _ = press(m, special(tea.KeyRight))

	assert.Contains(t, m.render(), "Opens on the symbol, one line")
}

func TestViewScrolls(t *testing.T) {
	m := newModel(settings.Default(), t.TempDir(), ".splint.yml", nil)
	m.height = 8
	m.focus(len(m.rows) - 1)

	assert.Positive(t, m.offset)
	assert.LessOrEqual(t, m.offset+m.visibleRows(), len(m.rows))
}

func TestCaretText(t *testing.T) {
	out := caretText("bindings", 4, 20)
	assert.Contains(t, out, caretGlyph)
	assert.True(t, strings.Contains(out, "bind"))
}

func TestValueText(t *testing.T) {
	assert.Equal(t, checkOn, valueText(field{kind: kindBool}, value{flag: true}))
	assert.Equal(t, checkOff, valueText(field{kind: kindBool}, value{}))
	assert.Equal(t, listEmpty, valueText(field{kind: kindList}, value{}))
	assert.Equal(t, "a, b", valueText(field{kind: kindList}, value{text: "a, b"}))
}
