package tui

import (
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"strings"
	"testing"
)

func TestCounterDeltasAndDrift(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(tabRules)
	next := firewall.Demo()
	*next.Rules[0].Packets += 25
	*next.Rules[0].Bytes = 0
	m.applyCollection(result{inv: next})
	text := strings.Join(m.s.ruleSummary(), " ")
	if !strings.Contains(text, "(+25)") || !strings.Contains(text, "(reset)") {
		t.Fatal(text)
	}
	next = firewall.Demo()
	next.Chains[0].Policy = "ACCEPT"
	m.applyCollection(result{inv: next})
	if len(m.s.previousRules) != 0 {
		t.Fatal("counter comparison survived drift")
	}
}
func TestServiceSearchAndSort(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(tabServices)
	m.s.filter = "demo-db"
	if m.s.rowCount() != 1 || !strings.Contains(strings.Join(m.s.detailLines(), " "), "Loopback") {
		t.Fatal("process search")
	}
	m.s.filter = ""
	m.sortBy("Process")
	if m.s.visibleSockets()[0].Process != "demo-db" {
		t.Fatal("wrong process sort")
	}
}
