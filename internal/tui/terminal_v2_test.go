package tui

import (
	tea "charm.land/bubbletea/v2"
	"testing"
)

func TestV2TerminalEvents(t *testing.T) {
	m := editorFixture(t)
	v := m.View()
	if !v.AltScreen || !v.ReportFocus || v.MouseMode != tea.MouseModeAllMotion {
		t.Fatal("terminal view configuration")
	}
	m.Update(tea.PasteMsg{Content: "x"})
	if m.dialog != nil {
		t.Fatal("paste triggered deletion")
	}
	m.Update(tea.KeyPressMsg{Text: "/"})
	m.Update(tea.PasteMsg{Content: "443"})
	if m.s.filter != "443" {
		t.Fatal("filter paste")
	}
	m.Update(tea.PasteMsg{Content: "\nA"})
	if m.s.filter != "443" {
		t.Fatal("control character paste accepted")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	p := normalizePointer(tea.MouseReleaseMsg{X: 3, Y: 7, Button: tea.MouseLeft})
	if p.Action != pointerActionRelease || p.X != 3 || p.Y != 7 {
		t.Fatal("mouse normalization")
	}
	m.theme = themeIndex("light")
	if palettes[m.theme].name != "light" {
		t.Fatal("missing light theme")
	}
}
