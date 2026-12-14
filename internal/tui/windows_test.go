package tui

import (
	"github.com/AmpedWasTaken/Wallux/internal/host"
	"testing"
)

func TestLongSessionPauseAndMissingBuckets(t *testing.T) {
	m := demoApp(120, 40)
	rates := []host.Rate{{Name: "demo0", Valid: true}}
	for i := range 86400 {
		rates[0].RxBPS = float64(i)
		m.s.history.recordWindow(rates, int64(i), retentionSeconds)
	}
	if n := len(m.s.history["demo0"]); n != 3600 {
		t.Fatal(n)
	}
	m.freezeTraffic()
	m.s.history.recordWindow(rates, 86400, retentionSeconds)
	m.browseHistory(1)
	pts := m.displayTraffic().trafficWindow("demo0")
	if pts[59].slot != 86339 {
		t.Fatal(pts[59])
	}
	pts[4].valid = false
	reduced := reduceTraffic(pts, 60, 6)
	if reduced[0].valid || reduced[5].rx != 86339 {
		t.Fatal(reduced)
	}
	m.freezeTraffic()
	if m.displayTraffic().trafficWindow("demo0")[59].slot != 86400 {
		t.Fatal("failed to resume")
	}
}
