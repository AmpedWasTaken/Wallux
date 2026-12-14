package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"testing"
)

func TestSettingsAndViewport(t *testing.T) {
	m := demoApp(80, 12)
	m.setTab(tabSettings)
	if m.navStart() == 0 {
		t.Fatal("hidden active view")
	}
	m.mouse(pointerEvent{X: 3, Y: 4, Button: tea.MouseLeft})
	if m.s.tab != len(tabs)-5 {
		t.Fatal("wrong scrolled nav target", m.s.tab)
	}
	m.setTab(tabSettings)
	m.s.selected = 2
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.mouseOff || m.View().MouseMode == tea.MouseModeAllMotion {
		t.Fatal("mouse still enabled")
	}
	p := m.preferenceSnapshot()
	if p.validate() != nil || !p.MouseOff {
		t.Fatal(p)
	}
	m.key(tea.KeyPressMsg{Mod: tea.ModCtrl, Code: 'r'})
	if m.mouseOff {
		t.Fatal("reset failed")
	}
	p.Refresh = 1
	if p.validate() == nil {
		t.Fatal("accepted invalid refresh interval")
	}
}
func TestFilterSelectResizeAndCommit(t *testing.T) {
	m := demoApp(160, 50)
	m.builder = newBuilder(m.s.inv, "")
	b := m.builder
	b.step = 0
	b.openSelect()
	m.paste("output")
	if len(b.menu.options) != 1 {
		t.Fatal(b.menu.options)
	}
	m.Update(tea.WindowSizeMsg{Width: 38, Height: 12})
	if lipgloss.Width(m.render()) != 38 {
		t.Fatal("dropdown overflow")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if b.draft.target.Name != "OUTPUT" {
		t.Fatal("wrong original index")
	}
	b.openSelect()
	m.paste("none")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if b.menu == nil {
		t.Fatal("committed empty selection")
	}
	m.builder = nil
	m.commands = &commandPalette{query: "ovrvw"}
	if r := m.paletteMatches(); len(r) == 0 || r[0].tab != 0 {
		t.Fatal(r)
	}
}
