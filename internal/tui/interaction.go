package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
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
	m.paneHint = false
	if m.builder != nil {
		m.builder.hover = noHover
	}
}
func (m *app) plainTable() bool {
	return !m.s.search && m.tableActive() && m.builder == nil && !m.draftView && m.changePlan == nil && m.dialog == nil && m.commands == nil
}
func (m *app) toolbarHit(x, y int, g layout) string {
	if !g.valid || !m.plainTable() || m.s.tab != 1 || m.tableHeaderRows(g) < 5 || y < 4 || y >= 7 {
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
func needsRule(key string) bool {
	switch key {
	case "e", "d", "x", "K", "J":
		return true
	}
	return false
}

func (m *app) ruleUnavailable() bool {
	return m.s.loading || m.s.selected < 0 || m.s.selected >= m.s.rowCount()
}
func (m *app) buttonDisabled(key string) bool {
	return m.actionReason(key) != ""
}

// Render and hit-test the same button widths. No layout shifts across states.
func (m *app) toolbarLine(g layout, line int, disabled bool) string {
	out := m.paint(" ", "")
	used := 1
	for index, b := range toolbarButtons(g.main - 4) {
		if index > 0 {
			out += m.paint(" ", "")
			used++
		}
		n := len(b.label) + 2
		state := "brand"
		switch {
		case m.s.search || disabled && needsRule(b.key) || m.buttonDisabled(b.key):
			state = "disabled"
		case m.pointer.pressedButton == b.key && m.pointer.hoverButton == b.key:
			state = "pressed"
		case m.pointer.hoverButton == b.key:
			state = "rowhover"
		}
		switch line {
		case 0:
			out += m.paint("┌"+strings.Repeat("─", n)+"┐", frameTone(state))
		case 1:
			out += m.framed("│", " "+b.label+" ", "│", state)
		case 2:
			out += m.paint("└"+strings.Repeat("─", n)+"┘", frameTone(state))
		}
		used += n + 2
	}
	return out + m.paint(strings.Repeat(" ", max(0, g.main-3-used)), "")
}
func (m *app) tablePointer(v pointerEvent) bool {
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
		total := m.s.rowCount()
		visible := max(1, g.body-2-m.tableHeaderRows(g))
		i := scrollStart(m.s.selected, total, visible) + row
		if row >= 0 && row < visible && i >= 0 && i < total {
			m.pointer.hoverRow = i
			m.pointer.rowHover = true
		}
	}
	if v.Button == tea.MouseWheelUp || v.Button == tea.MouseWheelDown || v.Button == tea.MouseWheelLeft || v.Button == tea.MouseWheelRight {
		m.clearPointer()
		return false
	}
	if v.Action == pointerActionMotion {
		if m.pointer.pressedButton != "" && hit != m.pointer.pressedButton {
			m.pointer.pressedButton = ""
		}
		return true
	}
	if v.Action == pointerActionRelease {
		pressed := m.pointer.pressedButton
		m.pointer.pressedButton = ""
		if pressed != "" && pressed == hit && !m.buttonDisabled(hit) {
			m.key(tea.KeyPressMsg{Text: hit})
		}
		return true
	}
	if v.Action == pointerActionPress {
		if v.Button == tea.MouseRight && (m.s.tab == tabRules || m.s.tab == tabServices) && m.pointer.rowHover && !m.s.loading {
			m.s.selected = m.pointer.hoverRow
			m.paneFocus = paneMain
			m.inspectorOffset = 0
			m.clearPointer()
			m.commands = &commandPalette{contextual: true}
			return true
		}
		m.pointer.pressedButton = ""
		if hit != "" {
			if v.Button == tea.MouseLeft && !m.buttonDisabled(hit) {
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

// Visit marks in display order, staying inside the current chain and filter.
func (m *app) jumpMark(back bool) {
	if len(m.marks) == 0 {
		m.draftNotice = "No marks yet · Space marks a rule"
		return
	}
	rows := m.s.visibleRules()
	i, step := m.s.selected, 1
	if back {
		step = -1
		if i < 0 {
			i = 0
		}
	}
	for range rows {
		i = (i + step + len(rows)) % len(rows)
		if m.marks[refOf(rows[i])] {
			m.s.selected = i
			return
		}
	}
	m.draftNotice = "No marks in this view · Check filters"
}

// Resolve the editor capability once for the current selection. The same
// answer drives the toolbar, context menu and pointer hints.
type ruleAccess struct {
	ref              ruleRef
	chainOK, canEdit bool
}

func (m *app) actionReason(key string) string {
	if !needsRule(key) && key != "n" && key != "p" {
		return ""
	}
	if m.s.loading || len(m.s.inv.Sources) == 0 {
		return "Wait for a complete inventory source"
	}
	if key == "n" || key == "p" {
		for _, c := range m.s.inv.Chains {
			if direction(c) != "" {
				return ""
			}
		}
		return "No supported input or output chain"
	}
	ref, ok := m.cursorRef()
	if !ok {
		return "Select a rule first"
	}
	if m.access == nil || m.access.ref != ref {
		a := &ruleAccess{ref: ref}
		r := m.s.visibleRules()[m.s.selected]
		for _, c := range m.s.inv.Chains {
			if c.Family == r.Family && c.Backend == r.Backend && c.Table == r.Table && c.Name == r.Chain && direction(c) != "" {
				a.chainOK = true
				_, err := editableRule(r, c)
				a.canEdit = err == nil
				break
			}
		}
		m.access = a
	}
	if !m.access.chainOK {
		return "This chain is outside the editor's supported scope"
	}
	if !m.access.canEdit && (key == "e" || key == "d") {
		return "Editor cannot preserve this rule's syntax · Enter inspects it"
	}
	if key == "K" && ref.Position == 1 && len(m.drafts) == 0 {
		return "Already first in chain order"
	}
	return ""
}
