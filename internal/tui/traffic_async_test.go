package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/host"
)

func TestHistoryTimeSlots(t *testing.T) {
	h := trafficHistory{}
	rate := []host.Rate{{Name: "eth0", RxBPS: 100, TxBPS: 20, Valid: true}}
	h.recordAt(rate, 100)
	h.recordAt(rate, 103)
	p := h["eth0"]
	if len(p) != 4 || p[1].valid || p[2].valid || p[3].slot != 103 {
		t.Fatal("missing elapsed slots", p)
	}
	h.recordAt(rate, 103)
	if len(h["eth0"]) != 4 {
		t.Fatal("duplicate second grew history")
	}
	h.recordAt(rate, 180)
	p = h["eth0"]
	if len(p) != 60 || p[0].valid || !p[59].valid {
		t.Fatal("long gap not bounded")
	}
	if label := historyLabel(p, 60, false); !strings.Contains(label, "Last 60s") || !strings.Contains(label, "peak RX 100 bps") {
		t.Fatal(label)
	}
}
func TestAsyncSampleRejectsStale(t *testing.T) {
	m := demoApp(120, 30)
	m.s.sampled = time.Now().Add(-time.Second)
	cmd := m.sampleCmd()
	if cmd == nil || m.sampleCmd() != nil {
		t.Fatal("more than one sample in flight")
	}
	v := cmd().(trafficSample)
	m.sampleGeneration++
	m.applySample(v)
	if m.samplePending || len(m.s.rates) != 0 {
		t.Fatal("stale result applied")
	}
	cmd = m.sampleCmd()
	if cmd == nil {
		t.Fatal("sampler blocked")
	}
	m.applySample(cmd().(trafficSample))
	if m.samplePending || len(m.s.rates) == 0 {
		t.Fatal("valid sample not applied")
	}
}
