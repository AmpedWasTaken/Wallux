package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
	v := m.View()
	if !strings.Contains(v, "▸ [x]") || !strings.Contains(v, "1 marked") {
		t.Fatal("combined states missing")
	}
	g := m.layout()
	x, y := g.sidebar+10, 5
	m.mouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m.mouse(tea.MouseMsg{X: 0, Y: y, Action: tea.MouseActionMotion})
	m.mouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
	if m.builder != nil {
		t.Fatal("drag away executed action")
	}
	m.mouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m.Update(tea.BlurMsg{})
	m.mouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
	if m.builder != nil {
		t.Fatal("blur executed action")
	}
	m.s.search = true
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("no-such-rule")})
	if m.s.selected != -1 {
		t.Fatal("filter silently selected a different rule")
	}
	m.key(tea.KeyMsg{Type: tea.KeyEsc})
	if m.s.selected != -1 || !m.marks[ref] {
		t.Fatal("selection changed on clearing filter")
	}
	for _, size := range [][2]int{{38, 12}, {80, 24}, {120, 30}, {180, 40}} {
		m.width, m.height = size[0], size[1]
		if lipgloss.Width(m.View()) > size[0] || lipgloss.Height(m.View()) != size[1] {
			t.Fatal("overflow")
		}
	}
}
