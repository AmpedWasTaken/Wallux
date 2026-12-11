package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSmartFormMouse(t *testing.T) {
	m := demoApp(150, 30)
	m.setTab(1)
	m.key(tea.KeyPressMsg{Text: "n"})
	g := geometry(m.width, m.height)
	mouse := func(row int, action pointerAction, button tea.MouseButton) {
		m.mouse(pointerEvent{X: g.sidebar + 2, Y: 4 + row, Action: action, Button: button})
	}
	mouse(3, pointerActionMotion, tea.MouseNone)
	if m.builder.hover != 1 || m.builder.step != 0 {
		t.Fatal("hover must not select or mutate")
	}
	mouse(3, pointerActionPress, tea.MouseLeft)
	if m.builder.step != 1 {
		t.Fatal("click did not focus")
	}
	mouse(3, pointerActionPress, tea.MouseLeft)
	if m.builder.menu == nil {
		t.Fatal("dropdown did not open")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyDown})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.builder.draft.action != "ACCEPT" {
		t.Fatal("action did not change")
	}
	mouse(0, pointerActionPress, tea.MouseLeft)
	if !m.builder.advanced || !strings.Contains(m.render(), "Interface") {
		t.Fatal("advanced mode missing")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyF3})
	mouse(2, pointerActionPress, tea.MouseLeft)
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
