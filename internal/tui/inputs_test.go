package tui

import (
	tea "charm.land/bubbletea/v2"
	"testing"
)

func TestSelectCancelAndCommit(t *testing.T) {
	m := demoApp(120, 30)
	m.builder = newBuilder(m.s.inv, "")
	b := m.builder
	b.step = 1
	m.smartKey(tea.KeyPressMsg{Code: tea.KeyF5})
	m.smartKey(tea.KeyPressMsg{Code: tea.KeyDown})
	if b.draft.action != "DROP" {
		t.Fatal("navigation changed value")
	}
	m.smartKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.builder == nil || b.menu != nil || b.draft.action != "DROP" {
		t.Fatal("cancel failed")
	}
	m.smartKey(tea.KeyPressMsg{Code: tea.KeyF5})
	m.smartKey(tea.KeyPressMsg{Code: tea.KeyDown})
	m.smartKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if b.draft.action != "ACCEPT" || b.menu != nil {
		t.Fatal("commit failed")
	}
}
func TestCursorInput(t *testing.T) {
	var c cursorInput
	s := "443"
	c.edit(3, &s, tea.KeyPressMsg{Code: tea.KeyHome}, "0123456789")
	c.edit(3, &s, tea.KeyPressMsg{Text: "8"}, "0123456789")
	if s != "8443" {
		t.Fatal(s)
	}
	c.edit(3, &s, tea.KeyPressMsg{Code: tea.KeyDelete}, "0123456789")
	if s != "843" {
		t.Fatal(s)
	}
	c.edit(3, &s, tea.KeyPressMsg{Text: "1x2"}, "0123456789")
	if s != "843" {
		t.Fatal("invalid paste partially inserted")
	}
}
