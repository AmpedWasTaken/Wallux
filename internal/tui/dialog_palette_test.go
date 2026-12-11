package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestDeletionConfirmation(t *testing.T) {
	m := editorFixture(t)
	m.selectedRuleAction("delete")
	if m.dialog == nil || len(m.drafts) != 0 {
		t.Fatal("not deferred")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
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
	p, ok := m.modal()
	if !ok {
		t.Fatal("missing modal")
	}
	g := p.g
	m.mouse(pointerEvent{X: p.x + 15, Y: p.y + g.body - 2, Action: pointerActionPress, Button: tea.MouseLeft})
	if m.dialog != nil || len(m.drafts) != 1 {
		t.Fatalf("mouse confirmation failed: %v %d %v", g, len(m.drafts), m.dialog)
	}
}
func TestCommandPalette(t *testing.T) {
	m := demoApp(120, 30)
	m.key(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	m.key(tea.KeyPressMsg{Text: "new rule"})
	if len(m.paletteMatches()) != 1 {
		t.Fatal("filter failed")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.commands != nil || m.builder == nil || m.s.tab != 1 {
		t.Fatal("command failed")
	}
	m.builder = nil
	m.key(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	for _, sz := range [][2]int{{38, 12}, {80, 24}, {120, 30}} {
		m.width, m.height = sz[0], sz[1]
		if lipgloss.Width(m.render()) > sz[0] || lipgloss.Height(m.render()) != sz[1] {
			t.Fatal("palette overflow")
		}
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.commands != nil {
		t.Fatal("escape failed")
	}
}
