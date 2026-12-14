package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
	"strings"
	"testing"
)

func TestServiceToQueue(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(tabServices)
	m.s.filter = "demo-db"
	key := func(k string) { m.key(tea.KeyPressMsg{Text: k}) }
	enter := func() { m.key(tea.KeyPressMsg{Code: tea.KeyEnter}) }
	key("n")
	if m.builder == nil || m.builder.draft.port != "5432" || m.builder.draft.local != "127.0.0.1/32" || len(m.builder.chains) != 1 {
		t.Fatal(m.builder, m.draftNotice)
	}
	for range 5 {
		enter()
	}
	if m.builder.step != 4 || !strings.Contains(m.builder.err, "source CIDR") {
		t.Fatal(m.builder)
	}
	for _, r := range "127.0.0.1/32" {
		m.key(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	for range 5 {
		enter()
	}
	if !m.draftView || len(m.drafts) != 1 || m.builder != nil {
		t.Fatal(m.builder, m.draftNotice)
	}
	key("v")
	if m.changePlan == nil || m.changePlan.Operations[0].Spec.Local != "127.0.0.1/32" || m.planArmed {
		t.Fatal(m.draftNotice)
	}
}
func TestServiceContext(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(tabServices)
	m.sortBy("Process")
	g := m.layout()
	m.mouse(pointerEvent{X: g.sidebar + 7, Y: 4 + m.tableHeaderRows(g), Button: tea.MouseRight})
	if m.commands == nil || !m.commands.contextual {
		t.Fatal("no menu")
	}
	m.runPalette(1)
	if m.builder == nil || m.builder.draft.port != "5432" {
		t.Fatal(m.builder)
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.builder != nil || len(m.drafts) > 0 || m.s.tab != tabServices {
		t.Fatal("cancel")
	}
	m.s.filter = "missing"
	m.draftService()
	if m.builder != nil || m.draftNotice == "" {
		t.Fatal("no selection")
	}
}
func TestServiceFamily(t *testing.T) {
	inv := firewall.Demo()
	socket := host.Socket{Protocol: "udp6", Address: "::", Port: 53}
	if _, err := serviceBuilder(inv, socket); err == nil {
		t.Fatal("IPv6 in IPv4")
	}
	inv.Chains = append(inv.Chains, firewall.Chain{Backend: "nftables", Family: "inet", Table: "test", Name: "custom", Hook: "input", Type: "filter"})
	b, err := serviceBuilder(inv, socket)
	if err != nil || b.draft.protocol != "udp" || b.draft.local != "::/0" || len(b.chains) != 1 {
		t.Fatal(b, err)
	}
	b.draft.peer = "192.0.2.0/24"
	if b.draft.validate() == nil {
		t.Fatal("mixed families")
	}
	b.draft.peer = "2001:db8::/32"
	if err := b.draft.validate(); err != nil {
		t.Fatal(err)
	}
	for _, addr := range []string{"", "::ffff:127.0.0.1", "fe80::1", "0.0.0.0"} {
		socket.Address = addr
		if _, err := serviceBuilder(inv, socket); err == nil {
			t.Fatal(addr)
		}
	}
}
