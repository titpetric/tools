package configcmd

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	settings "github.com/titpetric/tools/splint/config"
)

// model is the bubbletea model of the setup screen.
type model struct {
	dir  string
	path string
	raw  []byte
	cfg  *settings.Config

	groups []section
	fields []field
	rows   []row
	state  []value
	initial []value

	collapsed map[string]bool

	cursor int
	caret  int
	offset int

	width, height int
	saved         bool
	status        string
	keys          keyMap
}

// row is one line the cursor moves over.
type row struct {
	section int
	field   int
	button  int
}

// keyMap is the keys the screen answers to.
type keyMap struct {
	up, down, left, right, toggle, enter key.Binding
	save, discard, quit, pageUp, pageDown key.Binding
}

// defaultKeyMap returns the keys the screen answers to.
func defaultKeyMap() keyMap {
	return keyMap{
		up:       key.NewBinding(key.WithKeys("up", "shift+tab")),
		down:     key.NewBinding(key.WithKeys("down", "tab")),
		left:     key.NewBinding(key.WithKeys("left")),
		right:    key.NewBinding(key.WithKeys("right")),
		toggle:   key.NewBinding(key.WithKeys(" ", "space")),
		enter:    key.NewBinding(key.WithKeys("enter")),
		save:     key.NewBinding(key.WithKeys("f10", "ctrl+s")),
		discard:  key.NewBinding(key.WithKeys("esc")),
		quit:     key.NewBinding(key.WithKeys("ctrl+c")),
		pageUp:   key.NewBinding(key.WithKeys("pgup")),
		pageDown: key.NewBinding(key.WithKeys("pgdown")),
	}
}

// newModel returns the setup screen for a configuration document.
func newModel(cfg *settings.Config, dir, path string, raw []byte) model {
	m := model{
		dir:       dir,
		path:      path,
		raw:       raw,
		cfg:       cfg,
		collapsed: map[string]bool{},
		width:     80,
		height:    24,
		keys:      defaultKeyMap(),
	}

	m.groups = sections()
	for _, group := range m.groups {
		m.fields = append(m.fields, group.fields...)
	}

	m.state = make([]value, len(m.fields))
	for i, f := range m.fields {
		m.state[i] = f.state(cfg)
	}
	m.initial = slices.Clone(m.state)

	m.rebuild()
	m.focus(0)
	return m
}

// Init implements tea.Model.
func (m model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ensureVisible()
		return m, nil
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// Saved reports that the screen wrote the document before it exited.
func (m model) Saved() bool {
	return m.saved
}

// rebuild lists the visible rows: a heading per section, its settings, and the buttons.
func (m *model) rebuild() {
	m.rows = nil
	index := 0
	for i, group := range m.groups {
		m.rows = append(m.rows, row{section: i, field: -1})
		if m.collapsed[group.title] {
			index += len(group.fields)
			continue
		}
		for range group.fields {
			m.rows = append(m.rows, row{section: -1, field: index})
			index++
		}
	}
	m.rows = append(m.rows, row{section: -1, field: -1, button: 1})
	m.rows = append(m.rows, row{section: -1, field: -1, button: 2})
}

// onField reports the cursor standing on a setting.
func (m model) onField() bool {
	r := m.rows[m.cursor]
	return r.field >= 0
}

// onButton reports the button the cursor stands on, or zero.
func (m model) onButton() int {
	return m.rows[m.cursor].button
}

// dirty reports an edit the document does not hold.
func (m model) dirty() bool {
	for i, f := range m.fields {
		if !m.state[i].equal(m.initial[i], f.kind) {
			return true
		}
	}
	return false
}

// focus moves the cursor to a row and keeps it on screen.
func (m *model) focus(index int) {
	m.cursor = min(max(index, 0), len(m.rows)-1)
	m.ensureVisible()
	if m.onField() {
		field := m.rows[m.cursor].field
		if m.fields[field].isList() {
			m.caret = len([]rune(m.state[field].text))
		}
	}
}

// ensureVisible scrolls the window so the cursor stays on screen.
func (m *model) ensureVisible() {
	rows := m.visibleRows()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+rows {
		m.offset = m.cursor - rows + 1
	}
	m.offset = min(max(m.offset, 0), max(len(m.rows)-rows, 0))
}

// visibleRows returns the rows that fit inside the frame.
func (m model) visibleRows() int {
	return max(m.height-chromeRows, 1)
}

// pageSize returns the row distance page up and page down move.
func (m model) pageSize() int {
	return m.visibleRows()
}

// handleKey routes one key press.
func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.status = ""

	switch {
	case key.Matches(msg, m.keys.quit):
		return m, tea.Quit
	case key.Matches(msg, m.keys.up):
		m.focus(m.cursor - 1)
		return m, nil
	case key.Matches(msg, m.keys.down):
		m.focus(m.cursor + 1)
		return m, nil
	case key.Matches(msg, m.keys.pageUp):
		m.focus(m.cursor - m.pageSize())
		return m, nil
	case key.Matches(msg, m.keys.pageDown):
		m.focus(m.cursor + m.pageSize())
		return m, nil
	case key.Matches(msg, m.keys.save):
		return m.save()
	case key.Matches(msg, m.keys.discard):
		return m.leave()
	case key.Matches(msg, m.keys.enter):
		return m.activate()
	}

	return m.editKey(msg), nil
}

// editKey handles the keys that depend on the focused row.
func (m model) editKey(msg tea.KeyPressMsg) model {
	r := m.rows[m.cursor]

	if r.section >= 0 {
		m.toggleSection(msg, r.section)
		return m
	}
	if r.button != 0 {
		return m
	}

	f := m.fields[r.field]
	switch f.kind {
	case kindBool:
		if key.Matches(msg, m.keys.toggle) || key.Matches(msg, m.keys.left) || key.Matches(msg, m.keys.right) {
			m.state[r.field].flag = !m.state[r.field].flag
		}
	case kindEnum:
		switch {
		case key.Matches(msg, m.keys.left):
			m.cycle(r.field, -1)
		case key.Matches(msg, m.keys.right), key.Matches(msg, m.keys.toggle):
			m.cycle(r.field, 1)
		}
	default:
		m.typeKey(msg)
	}
	return m
}

// toggleSection collapses or expands a section on a left, right or space key.
func (m *model) toggleSection(msg tea.KeyPressMsg, index int) {
	title := m.groups[index].title
	switch {
	case key.Matches(msg, m.keys.left):
		m.collapsed[title] = true
	case key.Matches(msg, m.keys.right), key.Matches(msg, m.keys.toggle), key.Matches(msg, m.keys.enter):
		m.collapsed[title] = !m.collapsed[title]
	default:
		return
	}
	m.rebuild()
	m.focus(m.cursor)
}

// cycle moves an enum to the next or previous option.
func (m *model) cycle(index, delta int) {
	f := m.fields[index]
	options := f.enum
	at := slices.Index(options, m.state[index].text)
	if at < 0 {
		at = 0
	}
	m.state[index].text = options[(at+delta+len(options))%len(options)]
}

// typeKey edits the text of the focused setting at the caret.
func (m *model) typeKey(msg tea.KeyPressMsg) {
	index := m.rows[m.cursor].field
	v := &m.state[index]
	runes := []rune(v.text)
	m.caret = min(m.caret, len(runes))

	switch msg.String() {
	case "left":
		m.caret = max(m.caret-1, 0)
	case "right":
		m.caret = min(m.caret+1, len(runes))
	case "home":
		m.caret = 0
	case "end":
		m.caret = len(runes)
	case "backspace":
		if m.caret > 0 {
			v.text = string(slices.Delete(runes, m.caret-1, m.caret))
			m.caret--
		}
	case "delete":
		if m.caret < len(runes) {
			v.text = string(slices.Delete(runes, m.caret, m.caret+1))
		}
	default:
		typed := []rune(msg.Key().Text)
		if len(typed) == 0 {
			break
		}
		v.text = string(slices.Insert(runes, m.caret, typed...))
		m.caret += len(typed)
	}
}

// activate is what enter does on the focused row.
func (m model) activate() (tea.Model, tea.Cmd) {
	r := m.rows[m.cursor]
	switch {
	case r.button == 1:
		return m.save()
	case r.button == 2:
		return m, tea.Quit
	case r.section >= 0:
		title := m.groups[r.section].title
		m.collapsed[title] = !m.collapsed[title]
		m.rebuild()
		m.focus(m.cursor)
		return m, nil
	default:
		m.focusButton(1)
		return m, nil
	}
}

// focusButton moves the cursor to the save or discard button.
func (m *model) focusButton(button int) {
	for i, r := range m.rows {
		if r.button == button {
			m.focus(i)
			return
		}
	}
}

// leave is what escape does, asking once before it drops an edit.
func (m model) leave() (tea.Model, tea.Cmd) {
	if !m.dirty() || m.onButton() == 2 {
		return m, tea.Quit
	}
	m.focusButton(2)
	m.status = "Unsaved changes: ENTER discards them, up goes back to the settings"
	return m, nil
}

// save writes the changed settings and exits.
func (m model) save() (tea.Model, tea.Cmd) {
	if !m.dirty() {
		return m, tea.Quit
	}

	work := *m.cfg
	var changes []Change
	for i, f := range m.fields {
		if m.state[i].equal(m.initial[i], f.kind) {
			continue
		}
		if err := f.apply(&work, m.state[i]); err != nil {
			m.focusField(i)
			m.status = err.Error()
			return m, nil
		}
		changes = append(changes, Change{
			Path:  strings.Split(f.key, "."),
			Value: f.yamlValue(&work),
		})
	}

	data, err := Patch(m.raw, changes)
	if err != nil {
		m.status = err.Error()
		return m, nil
	}
	if err := writeFile(m.path, data); err != nil {
		m.status = err.Error()
		return m, nil
	}

	m.cfg = &work
	m.raw = data
	m.initial = slices.Clone(m.state)
	m.saved = true
	return m, tea.Quit
}

// focusField moves the cursor to the row of a setting.
func (m *model) focusField(index int) {
	for i, r := range m.rows {
		if r.field == index {
			m.focus(i)
			return
		}
	}
}
