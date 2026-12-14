package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type pane uint8

const (
	paneMain pane = iota
	paneNav
	paneInspector
)

func (m *app) workspaceActive() bool {
	return m.builder == nil && m.dialog == nil && m.commands == nil && m.changePlan == nil && !m.draftView && !m.help && !m.s.search && !m.s.detail
}
func (m *app) activePane() pane {
	if !m.workspaceActive() {
		return paneMain
	}
	g := m.layout()
	if m.paneFocus == paneNav && g.sidebar > 0 {
		return paneNav
	}
	if m.paneFocus == paneInspector && g.inspector > 0 {
		return paneInspector
	}
	return paneMain
}
func (m *app) cyclePane(reverse bool) {
	g := m.layout()
	panes := []pane{paneMain}
	if g.sidebar > 0 {
		panes = append(panes, paneNav)
	}
	if g.inspector > 0 {
		panes = append(panes, paneInspector)
	}
	index := 0
	for i, p := range panes {
		if p == m.activePane() {
			index = i
		}
	}
	delta := 1
	if reverse {
		delta = -1
	}
	m.paneFocus = panes[(index+delta+len(panes))%len(panes)]
	if m.paneFocus == paneNav {
		m.navCursor = m.s.tab
	}
	m.clearPointer()
}
func (m *app) paneKey(k string) bool {
	if !m.workspaceActive() {
		return false
	}
	if k == "f7" || k == "shift+f7" {
		m.cyclePane(k == "shift+f7")
		return true
	}
	if k == "f1" {
		m.paneHint = true
		return true
	}
	p := m.activePane()
	if p == paneMain {
		return false
	}
	// Non-main panes must never invoke a rule edit, delete, or management
	// action by falling through to the global rule shortcuts.
	if k == "esc" {
		m.paneFocus = paneMain
		return true
	}
	if k == "q" || k == "f4" || k == "f6" || k == "t" || k == "r" || k == "?" {
		return false
	}
	if len(k) == 1 && k[0] >= '0' && k[0] <= '9' {
		return false
	}
	if p == paneNav {
		switch k {
		case "up", "k":
			m.navCursor = max(0, m.navCursor-1)
		case "down", "j":
			m.navCursor = min(len(tabs)-1, m.navCursor+1)
		case "home":
			m.navCursor = 0
		case "end":
			m.navCursor = len(tabs) - 1
		case "enter":
			m.setTab(m.navCursor)
		}
	} else {
		switch k {
		case "up", "k":
			m.inspectorOffset--
		case "down", "j":
			m.inspectorOffset++
		case "pgup":
			m.inspectorOffset -= max(1, m.layout().body-2)
		case "pgdown":
			m.inspectorOffset += max(1, m.layout().body-2)
		case "home":
			m.inspectorOffset = 0
		case "end":
			m.inspectorOffset = 1 << 30
		case "enter":
			if len(m.s.detailLines()) > 0 {
				m.s.detail = true
				m.s.detailOffset = 0
				m.paneFocus = paneMain
			}
		}
		m.clampInspector()
	}
	return true
}
func (m *app) clampInspector() {
	g := m.layout()
	if g.inspector == 0 {
		m.inspectorOffset = 0
		return
	}
	m.inspectorOffset = max(0, min(m.inspectorOffset, max(0, len(m.inspector(g.inspector))-(g.body-2))))
}
func (m *app) paneMouse(v pointerEvent) bool {
	if !m.workspaceActive() {
		return false
	}
	g := m.layout()
	if !g.valid || v.Y < 3 || v.Y >= 3+g.body {
		return false
	}
	wheel := v.Button == tea.MouseWheelUp || v.Button == tea.MouseWheelDown
	press := v.Action == pointerActionPress && v.Button == tea.MouseLeft
	if !wheel && !press {
		return false
	}
	if g.inspector > 0 && v.X >= g.sidebar+g.main {
		m.clearPointer()
		m.paneFocus = paneInspector
		if wheel {
			delta := 3
			if v.Button == tea.MouseWheelUp {
				delta = -3
			}
			m.inspectorOffset += delta
			m.clampInspector()
		}
		return true
	}
	if g.sidebar > 0 && v.X < g.sidebar {
		m.clearPointer()
		start := m.navStart()
		if m.activePane() != paneNav {
			m.navCursor = m.s.tab
		}
		m.paneFocus = paneNav
		if press && v.Y >= 4 && v.Y < 2+g.body && v.Y-4+start < len(tabs) {
			m.setTab(v.Y - 4 + start)
			m.paneFocus = paneNav
			m.navCursor = m.s.tab
		}
		if wheel {
			if v.Button == tea.MouseWheelUp {
				m.navCursor = max(0, m.navCursor-1)
			} else {
				m.navCursor = min(len(tabs)-1, m.navCursor+1)
			}
		}
		return true
	}
	if v.X >= g.sidebar && v.X < g.sidebar+g.main {
		m.paneFocus = paneMain
	}
	return false
}
func (m *app) navStart() int {
	cursor := m.s.tab
	if m.activePane() == paneNav {
		cursor = m.navCursor
	}
	return scrollStart(cursor, len(tabs), max(1, m.layout().body-2))
}
func (m *app) paneTitle(p pane, title string) string {
	if m.workspaceActive() && m.activePane() == p {
		return "▸ " + title
	}
	return title
}
func (m *app) paneLabel() string {
	switch m.activePane() {
	case paneNav:
		return "Navigation"
	case paneInspector:
		return "Inspector"
	default:
		return "Workspace"
	}
}

var buttonHelp = map[string]string{
	"n": "New rule draft · n", "e": "Edit supported rule · e", "d": "Duplicate supported rule · d",
	"x": "Review staged deletion · x", "K": "Stage move up · K", "J": "Stage move down · J",
	"w": "Open change queue · w", "p": "Choose service preset · p",
}

func (m *app) hintLayer() *lipgloss.Layer {
	if !m.workspaceActive() || !m.layout().valid {
		return nil
	}
	msg := ""
	if !m.hintsOff {
		msg = buttonHelp[m.pointer.hoverButton]
	}
	if msg != "" && m.buttonDisabled(m.pointer.hoverButton) {
		msg = m.actionReason(m.pointer.hoverButton)
	}
	if msg == "" && m.paneHint {
		switch m.activePane() {
		case paneNav:
			msg = "↑↓ Choose view · Enter Open · F7 Next pane"
		case paneInspector:
			msg = "↑↓ Scroll details · Enter Full record · Esc Back"
		default:
			msg = "F7 Switch pane · Ctrl+K Commands · ? Shortcuts"
		}
	}
	if msg == "" {
		return nil
	}
	w := min(m.width-2, max(24, lipgloss.Width(msg)+4))
	// Place tips above the footer, away from the toolbar click targets.
	lines := textCells([]string{msg}, w-4)
	content := strings.Join(m.panel("Hint", lines, w, len(lines)+2), "\n")
	return lipgloss.NewLayer(content).ID("hint").X(max(0, (m.width-w)/2)).Y(m.height - 5 - len(lines)).Z(5)
}
func (m *app) paneStatus() string { return fmt.Sprintf(" F7 Pane: %s · F1 Hint", m.paneLabel()) }

func (m *app) tooltip(frame string) string {
	layer := m.hintLayer()
	if layer == nil {
		return frame
	}
	return lipgloss.NewCompositor(lipgloss.NewLayer(frame).ID("workbench"), layer).Render()
}
func (m *app) tooltipPointer(v pointerEvent) bool {
	if v.Action != pointerActionPress && v.Action != pointerActionRelease {
		return false
	}
	layer := m.hintLayer()
	if layer == nil {
		return false
	}
	if lipgloss.NewCompositor(layer).Hit(v.X, v.Y).ID() != "hint" {
		return false
	}
	// A visible overlay may obscure a row: dismiss it without selecting
	// or activating whatever happens to be underneath.
	m.clearPointer()
	return true
}
