package tui

import (
	"fmt"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	tea "github.com/charmbracelet/bubbletea"
)

// A rule reference is occurrence-specific within the observed inventory.
// A structural refresh invalidates marks rather than guessing at identity.
type ruleRef struct {
	Context, Identity string
	Position          int
}

func refOf(r firewall.Rule) ruleRef { return ruleRef{r.Context(), r.Identity, r.Position} }
func (m *app) cursorRef() (ruleRef, bool) {
	if m.s.tab != 1 || m.s.chainPicker {
		return ruleRef{}, false
	}
	rows := m.s.visibleRules()
	if m.s.selected < 0 || m.s.selected >= len(rows) {
		return ruleRef{}, false
	}
	return refOf(rows[m.s.selected]), true
}
func (m *app) restoreCursor(ref ruleRef, ok bool) {
	if m.s.tab != 1 || m.s.chainPicker {
		return
	}
	m.s.selected = -1
	if !ok {
		return
	}
	for i, r := range m.s.visibleRules() {
		if refOf(r) == ref {
			m.s.selected = i
			return
		}
	}
}
func (m *app) toggleMark() {
	ref, ok := m.cursorRef()
	if !ok || m.s.loading {
		return
	}
	if m.marks == nil {
		m.marks = map[ruleRef]bool{}
	}
	if m.marks[ref] {
		delete(m.marks, ref)
		return
	}
	if len(m.marks) >= 256 {
		m.draftNotice = "Selection limit: 256 rules"
		return
	}
	m.marks[ref] = true
}

type pointerState struct {
	hoverButton, pressedButton string
	hoverRow                   int
	rowHover                   bool
}

func (m *app) clearPointer() {
	m.pointer = pointerState{}
	if m.builder != nil {
		m.builder.hover = noHover
	}
}
func (m *app) plainTable() bool {
	return m.tableActive() && m.builder == nil && !m.draftView && m.changePlan == nil && m.dialog == nil && m.commands == nil
}
func (m *app) toolbarHit(x, y int, g layout) string {
	if !g.valid || !m.plainTable() || m.s.tab != 1 || m.tableHeaderRows(g) != 5 || y < 4 || y >= 7 {
		return ""
	}
	x -= g.sidebar + 2
	for _, b := range toolbarButtons(g.main - 4) {
		n := len(b.label) + 4
		if x >= 0 && x < n {
			return b.key
		}
		x -= n + 1
	}
	return ""
}
func (m *app) buttonDisabled(key string) bool {
	switch key {
	case "e", "d", "x", "K", "J":
		_, ok := m.cursorRef()
		return !ok || m.s.loading
	}
	return false
}

// Render and hit-test the same button widths. No layout shifts across states.
func (m *app) toolbarLine(g layout, line int) string {
	out := m.paint(" ", "")
	used := 1
	for index, b := range toolbarButtons(g.main - 4) {
		if index > 0 {
			out += m.paint(" ", "")
			used++
		}
		n := len(b.label) + 2
		v := []string{"┌" + strings.Repeat("─", n) + "┐", "│ " + b.label + " │", "└" + strings.Repeat("─", n) + "┘"}[line]
		tone := "border"
		if line == 1 {
			tone = "brand"
		}
		switch {
		case m.buttonDisabled(b.key):
			tone = "disabled"
		case m.pointer.pressedButton == b.key && m.pointer.hoverButton == b.key:
			tone = "pressed"
		case m.pointer.hoverButton == b.key:
			tone = "rowhover"
		}
		out += m.paint(v, tone)
		used += n + 2
	}
	return out + m.paint(strings.Repeat(" ", max(0, g.main-3-used)), "")
}
func (m *app) tablePointer(v tea.MouseMsg) bool {
	if !m.plainTable() {
		m.pointer = pointerState{}
		return false
	}
	g := m.layout()
	hit := m.toolbarHit(v.X, v.Y, g)
	m.pointer.hoverButton = hit
	m.pointer.rowHover = false
	if g.valid && v.X > g.sidebar && v.X < g.sidebar+g.main-3 {
		row := v.Y - 4 - m.tableHeaderRows(g)
		total := len(m.s.rows())
		visible := max(1, g.body-2-m.tableHeaderRows(g))
		i := scrollStart(m.s.selected, total, visible) + row
		if row >= 0 && row < visible && i >= 0 && i < total {
			m.pointer.hoverRow = i
			m.pointer.rowHover = true
		}
	}
	if v.Button == tea.MouseButtonWheelUp || v.Button == tea.MouseButtonWheelDown || v.Button == tea.MouseButtonWheelLeft || v.Button == tea.MouseButtonWheelRight {
		m.clearPointer()
		return false
	}
	if v.Action == tea.MouseActionMotion {
		if m.pointer.pressedButton != "" && hit != m.pointer.pressedButton {
			m.pointer.pressedButton = ""
		}
		return true
	}
	if v.Action == tea.MouseActionRelease {
		pressed := m.pointer.pressedButton
		m.pointer.pressedButton = ""
		if pressed != "" && pressed == hit && !m.buttonDisabled(hit) {
			m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(hit)})
		}
		return true
	}
	if v.Action == tea.MouseActionPress {
		m.pointer.pressedButton = ""
		if hit != "" {
			if v.Button == tea.MouseButtonLeft && !m.buttonDisabled(hit) {
				m.pointer.pressedButton = hit
			}
			return true
		}
	}
	return false
}
func (m *app) selectionLabel() string {
	if len(m.marks) == 0 {
		return "0 marked"
	}
	return fmt.Sprintf("%d marked · inspect only", len(m.marks))
}
