package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestModalIsolationAndResize(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(1)
	m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	p, ok := m.modal()
	if !ok || p.x == 0 {
		t.Fatal("not floating")
	}
	before := m.commands.selected
	m.Update(tea.MouseClickMsg{X: 2, Y: 6, Button: tea.MouseLeft})
	if m.commands == nil || m.commands.selected != before || m.s.tab != 1 {
		t.Fatal("background click leaked")
	}
	if v := m.View(); v.Cursor == nil || v.Cursor.Y != p.y+1 {
		t.Fatal("missing native palette cursor")
	}
	for _, size := range [][2]int{{38, 12}, {80, 24}, {132, 38}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if v := m.render(); lipgloss.Width(v) > size[0] || lipgloss.Height(v) != size[1] {
			t.Fatal("overlay overflow", size)
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.commands != nil {
		t.Fatal("escape did not dismiss modal")
	}
}
func TestMatchHighlightWidth(t *testing.T) {
	m := demoApp(100, 30)
	m.noColor = false
	m.s.filter = "tcp"
	text := "TCP │ dport 443"
	got := m.paintSearch(text, "rowhover")
	if ansi.Strip(got) != text || lipgloss.Width(got) != lipgloss.Width(text) || !strings.Contains(got, "\x1b[") {
		t.Fatal("highlight broke cell layout")
	}
}
