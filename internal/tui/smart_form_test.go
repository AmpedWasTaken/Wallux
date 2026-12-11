package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSmartFormMouse(t *testing.T) {
	m := demoApp(150, 30)
	m.setTab(1)
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	g := geometry(m.width, m.height)
	mouse := func(row int, action tea.MouseAction, button tea.MouseButton) {
		m.mouse(tea.MouseMsg{X: g.sidebar + 2, Y: 4 + row, Action: action, Button: button})
	}
	mouse(3, tea.MouseActionMotion, tea.MouseButtonNone)
	if m.builder.hover != 1 || m.builder.step != 0 {
		t.Fatal("hover must not select or mutate")
	}
	mouse(3, tea.MouseActionPress, tea.MouseButtonLeft)
	if m.builder.step != 1 {
		t.Fatal("click did not focus")
	}
	mouse(3, tea.MouseActionPress, tea.MouseButtonLeft)
	if m.builder.menu == nil {
		t.Fatal("dropdown did not open")
	}
	m.key(tea.KeyMsg{Type: tea.KeyDown})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.builder.draft.action != "ACCEPT" {
		t.Fatal("action did not change")
	}
	mouse(0, tea.MouseActionPress, tea.MouseButtonLeft)
	if !m.builder.advanced || !strings.Contains(m.View(), "Interface") {
		t.Fatal("advanced mode missing")
	}
	m.key(tea.KeyMsg{Type: tea.KeyF3})
	mouse(2, tea.MouseActionPress, tea.MouseButtonLeft)
	if m.builder.draft.port != "443" {
		t.Fatal("preset click failed")
	}
}

func TestInterfaceDraft(t *testing.T) {
	m := demoApp(150, 30)
	m.builder = newBuilder(m.s.inv, "")
	m.syncBuilderInterfaces()
	if len(m.builder.interfaces) < 2 {
		t.Fatal("missing local interfaces")
	}
	m.builder.cycleInterface(1)
	if !m.interfaceAvailable(m.builder.draft.iface) {
		t.Fatal("invalid interface")
	}
	m.builder.draft.port = "443"
	m.builder.draft.peer = "192.0.2.0/24"
	m.builder.step = 5
	m.builder.draft.iface = "missing-interface"
	m.queueDraft()
	if len(m.drafts) != 0 || m.builder == nil {
		t.Fatal("queued stale interface")
	}
}
