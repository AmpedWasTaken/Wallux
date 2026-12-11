package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestBorderedFormControls(t *testing.T) {
	m := editorFixture(t)
	m.width, m.height = 150, 45
	m.selectedRuleAction("replace")
	if m.builder == nil {
		t.Fatal("missing editor")
	}
	g := m.layout()
	rows, start := m.builder.formWindow(g)
	found := false
	for i := start; i < len(rows) && i < start+g.body-2; i++ {
		if rows[i].id == 1 && strings.Contains(rows[i].cell.text, "Action") {
			m.mouse(tea.MouseMsg{X: g.sidebar + 3, Y: 4 + i - start, Action: tea.MouseActionMotion, Button: tea.MouseButtonNone})
			if m.builder.hover != 1 || m.builder.step != 0 {
				t.Fatal("hover changed focus")
			}
			m.mouse(tea.MouseMsg{X: g.sidebar + 3, Y: 4 + i - start, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			if m.builder.step != 1 {
				t.Fatal("click did not select")
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatal("action control unavailable")
	}
	if !strings.Contains(m.View(), "EDIT RULE #1") || !strings.Contains(m.View(), "LIVE PREVIEW") {
		t.Fatal("missing edit title or preview")
	}
	for _, sz := range [][2]int{{38, 12}, {80, 24}, {120, 30}, {150, 45}} {
		m.width, m.height = sz[0], sz[1]
		view := m.View()
		if lipgloss.Width(view) > sz[0] || lipgloss.Height(view) != sz[1] {
			t.Fatal("layout overflow")
		}
	}
}
