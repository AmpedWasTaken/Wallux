package changes

import (
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"testing"
)

func TestBootComparison(t *testing.T) {
	i := firewall.Demo()
	r := bootRecord{"fixture", "first", Baseline(i)}
	if got := r.compare("second", i); !got.PreviousBoot || got.Comparison != "matches" {
		t.Fatal(got)
	}
	i.Rules = nil
	if got := r.compare("first", i); got.PreviousBoot || got.Comparison != "different" {
		t.Fatal(got)
	}
	i.Warnings = []string{"partial"}
	if r.compare("second", i).Comparison != "unknown" || r.compare("second", firewall.Inventory{}).Comparison != "unknown" {
		t.Fatal("claimed complete inventory")
	}
}
