package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestDeletionConfirmation(t *testing.T) {
	m := editorFixture(t)
	m.selectedRuleAction("delete")
	if m.dialog == nil || len(m.drafts) != 0 {
		t.Fatal("not deferred")
	}
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.dialog != nil || len(m.drafts) != 0 {
		t.Fatal("default must cancel")
	}
	m.selectedRuleAction("delete")
	m.s.inv.Chains[0].Policy = "ACCEPT"
	m.finishDialog(true)
	if len(m.drafts) != 0 || !strings.Contains(m.draftNotice, "changed") {
		t.Fatal("stale confirmation accepted")
	}
	m.selectedRuleAction("delete")
	g := m.layout()
	m.mouse(tea.MouseMsg{X: 15, Y: m.height - 4, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.dialog != nil || len(m.drafts) != 1 {
		t.Fatalf("mouse confirmation failed: %v %d %v", g, len(m.drafts), m.dialog)
	}
}
func TestCommandPalette(t *testing.T) {
	m := demoApp(120, 30)
	m.key(tea.KeyMsg{Type: tea.KeyCtrlK})
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("new rule")})
	if len(m.paletteMatches()) != 1 {
		t.Fatal("filter failed")
	}
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.commands != nil || m.builder == nil || m.s.tab != 1 {
		t.Fatal("command failed")
	}
	m.builder = nil
	m.key(tea.KeyMsg{Type: tea.KeyCtrlK})
	for _, sz := range [][2]int{{38, 12}, {80, 24}, {120, 30}} {
		m.width, m.height = sz[0], sz[1]
		if lipgloss.Width(m.View()) > sz[0] || lipgloss.Height(m.View()) != sz[1] {
			t.Fatal("palette overflow")
		}
	}
	m.key(tea.KeyMsg{Type: tea.KeyEsc})
	if m.commands != nil {
		t.Fatal("escape failed")
	}
}
