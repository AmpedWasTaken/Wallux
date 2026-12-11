package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestIndependentTableStates(t *testing.T) {
	m := editorFixture(t)
	m.toggleMark()
	ref, _ := m.cursorRef()
	m.sortBy("#")
	m.sortBy("#")
	if got, ok := m.cursorRef(); !ok || got != ref || !m.marks[ref] {
		t.Fatal("sort lost identity")
	}
	m.pointer.rowHover = true
	m.pointer.hoverRow = m.s.selected
	v := m.render()
	if !strings.Contains(v, "▸ [x]") || !strings.Contains(v, "1 marked") {
		t.Fatal("combined states missing")
	}
	g := m.layout()
	x, y := g.sidebar+10, 5
	m.mouse(pointerEvent{X: x, Y: y, Button: tea.MouseLeft, Action: pointerActionPress})
	m.mouse(pointerEvent{X: 0, Y: y, Action: pointerActionMotion})
	m.mouse(pointerEvent{X: x, Y: y, Button: tea.MouseLeft, Action: pointerActionRelease})
	if m.builder != nil {
		t.Fatal("drag away executed action")
	}
	m.mouse(pointerEvent{X: x, Y: y, Button: tea.MouseLeft, Action: pointerActionPress})
	m.Update(tea.BlurMsg{})
	m.mouse(pointerEvent{X: x, Y: y, Button: tea.MouseLeft, Action: pointerActionRelease})
	if m.builder != nil {
		t.Fatal("blur executed action")
	}
	m.s.search = true
	m.key(tea.KeyPressMsg{Text: "no-such-rule"})
	if m.s.selected != -1 {
		t.Fatal("filter silently selected a different rule")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.s.selected != -1 || !m.marks[ref] {
		t.Fatal("selection changed on clearing filter")
	}
	for _, size := range [][2]int{{38, 12}, {80, 24}, {120, 30}, {180, 40}} {
		m.width, m.height = size[0], size[1]
		if lipgloss.Width(m.render()) > size[0] || lipgloss.Height(m.render()) != size[1] {
			t.Fatal("overflow")
		}
	}
}
