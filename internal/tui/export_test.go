package tui

import (
	"bytes"
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"os"
	"strings"
	"testing"
)

func TestExportScopeAndOrder(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(tabRules)
	m.toggleMark()
	m.s.filter = "port:443"
	selected := m.s.report(m.marks)
	if len(selected.Records) != 1 || selected.Records[0][7] != m.s.inv.Rules[0].Raw {
		t.Fatal(selected)
	}
	filtered := m.s.report(nil)
	if len(filtered.Records) == 0 {
		t.Fatal("empty filtered report")
	}
	for _, row := range filtered.Records {
		if !strings.Contains(row[7], "--dport 443") {
			t.Fatal(row)
		}
	}
	path, err := selected.save(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatal(st, err)
	}
	var buf bytes.Buffer
	selected.Records[0][7] = " =1+1"
	if selected.write(&buf, true) != nil || !strings.Contains(buf.String(), "' =1+1") {
		t.Fatal(buf.String())
	}
}
func TestRuleContextAndCacheRefresh(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(1)
	g := m.layout()
	m.mouse(pointerEvent{X: g.sidebar + 10, Y: 5 + m.tableHeaderRows(g), Button: tea.MouseRight})
	if m.commands == nil || !m.commands.contextual || m.s.selected != 1 {
		t.Fatal("no row menu")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.s.detail {
		t.Fatal("wrong context target")
	}
	m.s.filter = "port:443"
	if m.s.rowCount() == 0 {
		t.Fatal("expected HTTPS entries")
	}
	m.applyCollection(result{})
	if m.s.rowCount() != 0 {
		t.Fatal("stale view")
	}
}
func BenchmarkRules10000(b *testing.B) {
	m := demoApp(132, 38)
	m.setTab(tabRules)
	m.s.inv.Rules = make([]firewall.Rule, 10000)
	for i := range m.s.inv.Rules {
		v := firewall.Rule{Position: i + 1, Chain: "INPUT", Backend: "iptables", Identity: fmt.Sprint(i), Raw: "-A INPUT -p tcp --dport 443 -j ACCEPT"}
		m.s.inv.Rules[i] = v
	}
	m.s.filter = "proto:tcp port:443"
	m.s.ruleSort = sortChoice{Key: "#", Desc: true}
	b.Run("filter_and_sort", func(b *testing.B) {
		for b.Loop() {
			m.s.view = nil
			if m.s.rowCount() != 10000 {
				b.Fatal("bad projection")
			}
		}
	})
	b.Run("move_and_render", func(b *testing.B) {
		for b.Loop() {
			m.move(1)
			m.render()
		}
	})
}
