package tui

import (
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
)

func TestExplorer(t *testing.T) {
	s := state{inv: firewall.Demo()}
	options := chainContexts(s.inv)
	if len(options) != 2 {
		t.Fatalf("want two chains, got %v", options)
	}
	s.selected = 1
	s.selectChain()
	if s.chain != options[0] || len(s.visibleRules()) != 4 {
		t.Fatalf("unexpected selection %q", s.chain)
	}
	s.filter = "443"
	if len(s.visibleRules()) != 2 {
		t.Fatal("filter mismatch")
	}
	s.selected = 2
	s.selectChain()
	if len(s.visibleRules()) != 0 {
		t.Fatal("empty chain not preserved")
	}
}

func TestTrafficHistory(t *testing.T) {
	h := trafficHistory{}
	for i := 0; i < 80; i++ {
		h.record([]host.Rate{{Name: "eth0", RxBPS: 8, TxBPS: 0, Valid: true}})
	}
	h.record([]host.Rate{{Name: "eth0"}})
	if len(h["eth0"]) != historyLimit {
		t.Fatal("history is unbounded")
	}
	rx, tx, peak := graph(h["eth0"], 3)
	if rx != "██·" || tx != "▁▁·" || peak != 8 {
		t.Fatalf("unexpected graph %q %q %v", rx, tx, peak)
	}
	h.record(nil)
	if len(h) != 0 {
		t.Fatal("stale interface retained")
	}
}
