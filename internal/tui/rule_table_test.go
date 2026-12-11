package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestTableToolbar(t *testing.T) {
	m := editorFixture(t)
	g := m.layout()
	v := m.View()
	for _, label := range []string{"│ New │", "│ Edit │", "Action", "Chain"} {
		if !strings.Contains(v, label) {
			t.Fatalf("missing %s", label)
		}
	}
	m.mouse(tea.MouseMsg{X: g.sidebar + 2 + 8, Y: 5, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.builder != nil {
		t.Fatal("action fired on press")
	}
	m.mouse(tea.MouseMsg{X: g.sidebar + 2 + 8, Y: 5, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft})
	if m.builder == nil || m.builder.draft.kind != "replace" {
		t.Fatal("edit button did not open existing rule")
	}
	m.builder = nil
	m.mouse(tea.MouseMsg{X: g.sidebar + 2, Y: 4 + m.tableHeaderRows(g) + 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.s.selected != 1 {
		t.Fatal("table click selected wrong row")
	}
	for _, size := range [][2]int{{38, 12}, {80, 24}, {120, 30}, {180, 40}} {
		m.width, m.height = size[0], size[1]
		for _, tab := range []int{1, 2} {
			m.setTab(tab)
			v := m.View()
			if lipgloss.Width(v) > size[0] || lipgloss.Height(v) != size[1] {
				t.Fatal("table overflow")
			}
		}
	}
}
