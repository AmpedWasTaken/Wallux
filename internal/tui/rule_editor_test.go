package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func editorFixture(t *testing.T) *app {
	t.Helper()
	m := demoApp(120, 30)
	inv, err := firewall.ParseIPTables([]byte("*filter\n:INPUT DROP [0:0]\n-A INPUT -s 192.0.2.0/24 -p tcp -m tcp --dport 443 -j ACCEPT\n-A INPUT -m conntrack --ctstate ESTABLISHED -j ACCEPT\nCOMMIT\n"), "ipv4", "iptables-legacy")
	if err != nil {
		t.Fatal(err)
	}
	inv.Sources = []string{"fixture"}
	m.s.inv = inv
	m.setTab(1)
	return m
}
func TestExistingEditor(t *testing.T) {
	m := editorFixture(t)
	m.selectedRuleAction("replace")
	if m.builder == nil || m.builder.draft.port != "443" || m.builder.draft.kind != "replace" {
		t.Fatal("not prefilled")
	}
	m.builder.draft.port = "8443"
	m.builder.step = 5
	m.queueDraft()
	if len(m.drafts) != 1 {
		t.Fatal(m.draftNotice)
	}
	m.draftView = false
	m.s.selected = 1
	m.selectedRuleAction("replace")
	if m.builder != nil || !strings.Contains(m.draftNotice, "losslessly") {
		t.Fatal("complex rule not rejected")
	}
	m.selectedRuleAction("delete")
	m.finishDialog(true)
	if len(m.drafts) != 2 {
		t.Fatal(m.draftNotice)
	}
	m.openPlan()
	if m.changePlan == nil || len(m.changePlan.Chains[0].After) != 1 || m.changePlan.Chains[0].After[0].Draft.Port != 8443 {
		t.Fatal("bad combined preview")
	}
	m.changePlan = nil
	m.s.inv.Chains[0].Policy = "ACCEPT"
	m.openPlan()
	if m.changePlan != nil || !strings.Contains(m.draftNotice, "changed") {
		t.Fatal("stale plan accepted")
	}
}
func TestMoveAndMouse(t *testing.T) {
	m := editorFixture(t)
	m.mouse(pointerEvent{X: 8, Y: m.height - 2, Action: pointerActionPress, Button: tea.MouseLeft})
	if m.builder == nil {
		t.Fatal("footer edit not clickable")
	}
	m.builder = nil
	m.s.selected = 1
	m.selectedRuleAction("up")
	m.openPlan()
	if m.changePlan == nil || m.changePlan.Chains[0].After[0].Original.Position != 2 {
		t.Fatal("move not staged")
	}
}
func TestNFTEditable(t *testing.T) {
	inv, err := firewall.ParseNFT([]byte(`{"nftables":[{"chain":{"family":"inet","table":"host","name":"in","hook":"input","type":"filter","policy":"drop"}},{"rule":{"family":"inet","table":"host","chain":"in","handle":3,"expr":[{"match":{"op":"==","left":{"payload":{"protocol":"ip","field":"saddr"}},"right":{"prefix":{"addr":"192.0.2.0","len":24}}}},{"match":{"op":"==","left":{"payload":{"protocol":"tcp","field":"dport"}},"right":443}},{"accept":null}]}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	d, err := editableRule(inv.Rules[0], inv.Chains[0])
	if err != nil || d.port != "443" || d.action != "ACCEPT" {
		t.Fatalf("nft rule: %+v %v", d, err)
	}
	inv.Rules[0].Raw = strings.Replace(inv.Rules[0].Raw, `{"accept":null}`, `{"counter":{"packets":1,"bytes":2}},{"accept":null}`, 1)
	if _, err := editableRule(inv.Rules[0], inv.Chains[0]); err == nil {
		t.Fatal("dropped counter silently")
	}
}

func TestEditRangeAndLocal(t *testing.T) {
	m := editorFixture(t)
	m.s.inv.Rules[0].Raw = "-A INPUT -s 192.0.2.1 -d 198.51.100.2 -p tcp -m tcp --dport 8000:8100 -j ACCEPT"
	m.selectedRuleAction("replace")
	b := m.builder
	if b == nil || !b.advanced || b.draft.local != "198.51.100.2/32" || b.draft.peer != "192.0.2.1/32" || b.draft.port != "8000-8100" {
		t.Fatal(b)
	}
	b.draft.port = "7000-7005"
	b.step = 5
	m.queueDraft()
	m.draftView = false
	m.selectedRuleAction("replace")
	if m.builder == nil || m.builder.editIndex != 0 || m.builder.draft.port != "7000-7005" {
		t.Fatal("lost staged edit")
	}
	m.builder.step = 5
	m.queueDraft()
	if len(m.drafts) != 1 {
		t.Fatal("duplicate replacement")
	}
	r := m.s.inv.Rules[0]
	r.Raw = "-A INPUT -p udp --dport 53 -j ACCEPT"
	d, err := editableRule(r, m.s.inv.Chains[0])
	if err != nil || d.peer != "0.0.0.0/0" {
		t.Fatal(d, err)
	}
}

func TestEditNativeRangeAndLocal(t *testing.T) {
	c := firewall.Chain{Backend: "nftables", Family: "inet", Table: "test", Name: "egress", Hook: "output", Type: "filter"}
	r := firewall.Rule{Backend: c.Backend, Family: c.Family, Table: c.Table, Chain: c.Name, Raw: `{"expr":[{"match":{"op":"==","left":{"payload":{"protocol":"ip6","field":"saddr"}},"right":"2001:db8::1"}},{"match":{"op":"==","left":{"payload":{"protocol":"ip6","field":"daddr"}},"right":"2001:db8::2"}},{"match":{"op":"==","left":{"payload":{"protocol":"udp","field":"dport"}},"right":{"range":[53,60]}}},{"drop":null}]}`}
	d, err := editableRule(r, c)
	if err != nil || d.port != "53-60" || d.local != "2001:db8::1/128" || d.peer != "2001:db8::2/128" {
		t.Fatal(d, err)
	}
	for _, bad := range []string{strings.Replace(r.Raw, "saddr", "daddr", 1), strings.Replace(r.Raw, "ip6", "ip", 1), strings.Replace(r.Raw, "53,60", "53,60,61", 1)} {
		r2 := r
		r2.Raw = bad
		if _, err := editableRule(r2, c); err == nil {
			t.Fatal(bad)
		}
	}
}
