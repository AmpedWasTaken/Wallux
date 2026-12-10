package snapshot

import (
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"path/filepath"
	"testing"
)

func TestRoundtrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state.json")
	i := firewall.Demo()
	if e := Save(p, i); e != nil {
		t.Fatal(e)
	}
	if e := Save(p, i); e == nil {
		t.Fatal("overwrote snapshot")
	}
	a, e := Load(p)
	if e != nil {
		t.Fatal(e)
	}
	if len(Diff(a, a)) != 0 {
		t.Fatal("unexpected diff")
	}
	b := a
	b.Inventory.Rules = nil
	if len(Diff(a, b)) == 0 {
		t.Fatal("missing removal")
	}
}
