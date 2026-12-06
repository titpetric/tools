package configcmd

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	settings "github.com/titpetric/tools/splint/config"
)

// special builds the key press for a named key.
func special(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code}
}

// text builds the key press for a printable character.
func text(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}

// press sends key presses to a model.
func press(m model, msgs ...tea.Msg) (model, tea.Cmd) {
	var cmd tea.Cmd
	for _, msg := range msgs {
		next, c := m.Update(msg)
		m, cmd = next.(model), c
	}
	return m, cmd
}

// quits reports whether a command closes the screen.
func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

// fieldIndex returns the index of a setting by key.
func fieldIndex(t *testing.T, m model, want string) int {
	t.Helper()
	for i, f := range m.fields {
		if f.key == want {
			return i
		}
	}
	t.Fatalf("no field %q", want)
	return -1
}

// stateOf returns the edited value of a setting by key.
func stateOf(t *testing.T, m model, want string) value {
	t.Helper()
	return m.state[fieldIndex(t, m, want)]
}

func TestModel_ToggleBoolean(t *testing.T) {
	m := newModel(settings.Default(), t.TempDir(), ".splint.yml", nil)
	m.focusField(fieldIndex(t, m, "godoc.brevity"))

	m, _ = press(m, text(' '))
	assert.True(t, stateOf(t, m, "godoc.brevity").flag)
	assert.True(t, m.dirty())

	m, _ = press(m, text(' '))
	assert.False(t, stateOf(t, m, "godoc.brevity").flag)
	assert.False(t, m.dirty())
}

func TestModel_CycleEnum(t *testing.T) {
	m := newModel(settings.Default(), t.TempDir(), ".splint.yml", nil)
	m.focusField(fieldIndex(t, m, "comments.exported"))

	m, _ = press(m, special(tea.KeyRight))
	assert.Equal(t, "none", stateOf(t, m, "comments.exported").text)

	m, _ = press(m, special(tea.KeyLeft))
	assert.Equal(t, "godoc", stateOf(t, m, "comments.exported").text)
}

func TestModel_EditList(t *testing.T) {
	m := newModel(settings.Default(), t.TempDir(), ".splint.yml", nil)
	m.focusField(fieldIndex(t, m, "pairing.allow"))

	for _, r := range "bindings" {
		m, _ = press(m, text(r))
	}
	assert.Equal(t, "bindings", stateOf(t, m, "pairing.allow").text)
	assert.True(t, m.dirty())
}

func TestModel_CollapseSection(t *testing.T) {
	m := newModel(settings.Default(), t.TempDir(), ".splint.yml", nil)
	m.focus(0)

	before := len(m.rows)
	m, _ = press(m, special(tea.KeyEnter))
	assert.Less(t, len(m.rows), before)

	m, _ = press(m, special(tea.KeyEnter))
	assert.Equal(t, before, len(m.rows))
}

func TestModel_LeaveDirty(t *testing.T) {
	m := newModel(settings.Default(), t.TempDir(), ".splint.yml", nil)
	m.focusField(fieldIndex(t, m, "godoc.brevity"))
	m, _ = press(m, text(' '))

	m, cmd := press(m, special(tea.KeyEsc))
	assert.False(t, quits(cmd))
	assert.Equal(t, 2, m.onButton())
	assert.NotEmpty(t, m.status)

	m, cmd = press(m, special(tea.KeyEnter))
	assert.True(t, quits(cmd))
}

func TestModel_Save(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".splint.yml")
	raw := []byte("# keep\nimports:\n  company:\n    - github.com/titpetric/\n")
	require.NoError(t, os.WriteFile(path, raw, 0o644))

	cfg, err := settings.Load(dir)
	require.NoError(t, err)

	m := newModel(cfg, dir, path, raw)
	m.focusField(fieldIndex(t, m, "comments.exported"))
	m, _ = press(m, special(tea.KeyRight))

	saved, cmd := m.save()
	m = saved.(model)
	require.True(t, quits(cmd))
	assert.True(t, m.Saved())

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "# keep")
	assert.Contains(t, string(data), "exported: none")
}

func TestModel_InvalidNumber(t *testing.T) {
	m := newModel(settings.Default(), t.TempDir(), ".splint.yml", nil)
	m.focusField(fieldIndex(t, m, "filecheck.max-lines"))

	for _, r := range "-1" {
		m, _ = press(m, text(r))
	}

	saved, _ := m.save()
	m = saved.(model)
	assert.False(t, m.Saved())
	assert.Contains(t, m.status, "not a count")
}
