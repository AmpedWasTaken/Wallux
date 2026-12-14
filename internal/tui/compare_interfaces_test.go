package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/AmpedWasTaken/Wallux/internal/host"
	"github.com/charmbracelet/x/ansi"
)

func TestComparisonSnapshotAndPointer(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(tabTraffic)
	m.s.sampled = time.Unix(100, 0)
	m.s.host.Interfaces = []host.Interface{{Name: "net0", RxErrors: 9, TxDrops: 43}, {Name: "net1"}}
	m.s.rates = []host.Rate{{Name: "net0", Valid: true, RxBPS: 848, TxBPS: 32}}
	m.s.host.Links = []host.Link{{Name: "net0", MTU: 1400, Flags: "up", Addresses: []string{"192.0.2.1/24"}}}
	m.mouse(pointerEvent{Y: m.height - 2, X: len(compareShortcut) + 1, Action: pointerActionPress, Button: tea.MouseLeft})
	if m.s.detail {
		t.Fatal("outside button")
	}
	m.mouse(pointerEvent{Y: m.height - 2, X: 1, Action: pointerActionPress, Button: tea.MouseLeft})
	m.applySample(trafficSample{at: time.Unix(101, 0), counters: []host.Interface{{Name: "later"}}})
	frame := ansi.Strip(m.render())
	for _, want := range []string{"net0", "net1", "848 bps", "192.0.2.1/24", "9 errors", "43 drops", "—"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("missing %s in %s", want, frame)
		}
	}
	if strings.Contains(frame, "later") || m.s.host.Interfaces[0].Name != "later" {
		t.Fatal("display changed with sample or collection stopped")
	}
	for _, size := range [][2]int{{38, 12}, {80, 24}, {100, 30}, {120, 40}, {160, 50}, {300, 66}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m.key(tea.KeyPressMsg{Code: tea.KeyEnd})
		view := m.View().Content
		if lipgloss.Width(view) != size[0] || lipgloss.Height(view) != size[1] || !strings.Contains(ansi.Strip(view), "refresh.") {
			t.Fatalf("scroll bounds at %v", size)
		}
	}
	m.mouse(pointerEvent{Y: m.height - 2, X: 1, Action: pointerActionPress, Button: tea.MouseLeft})
	if m.s.detail || m.comparison != nil {
		t.Fatal("back")
	}
	m.freezeTraffic()
	m.s.sampled = time.Unix(103, 0)
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !strings.Contains(m.subtitle(), "Paused sample · "+time.Unix(101, 0).Format("15:04:05")) {
		t.Fatal(m.subtitle())
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.s.detail || m.frozen == nil {
		t.Fatal("closed underlying pause")
	}
}

func TestInterruptedSamplePreservesHistory(t *testing.T) {
	m := demoApp(80, 24)
	m.s.sampled = time.Unix(100, 0)
	m.s.history.recordWindow([]host.Rate{{Name: "demo0", Valid: true}}, 100, retentionSeconds)
	m.applySample(trafficSample{at: time.Unix(101, 0), warnings: []string{"denied"}})
	m.applySample(trafficSample{at: time.Unix(102, 0), counters: host.Demo().Interfaces})
	m.applySample(trafficSample{at: time.Unix(103, 0), counters: host.Demo().Interfaces})
	h := m.s.history["demo0"]
	if len(h) != 4 || !h[0].valid || h[1].valid || h[2].valid || !h[3].valid {
		t.Fatal(h)
	}
}
