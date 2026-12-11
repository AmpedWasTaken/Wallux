package tui

import (
	"strings"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/host"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestPlotDimensionsAndGap(t *testing.T) {
	points := []trafficPoint{{rx: 5, valid: true}, {valid: false}, {rx: 5, valid: true}}
	rows := plot(points, 10, 3, 10, false, false)
	if len(rows) != 3 {
		t.Fatal("height")
	}
	for _, row := range rows {
		if lipgloss.Width(row) != 10 {
			t.Fatal("width")
		}
	}
	// Invalid intervals must not be joined: two samples give at most two dots.
	dots := 0
	for _, row := range rows {
		for _, r := range row {
			if r != ' ' {
				v := r - 0x2800
				for v > 0 {
					dots += int(v & 1)
					v >>= 1
				}
			}
		}
	}
	if dots != 2 {
		t.Fatalf("expected two points, got %d", dots)
	}
	if chartScale(points, false) != 5 {
		t.Fatal("scale")
	}
}
func TestTrafficViewAndTheme(t *testing.T) {
	m := demoApp(115, 32)
	m.s.tab = 3
	m.s.rates = []host.Rate{{Name: "demo0", RxBPS: 1000000, TxBPS: 100000, RxPPS: 20, TxPPS: 10, Valid: true}}
	for i := 0; i < 60; i++ {
		m.s.history.record(m.s.rates)
	}
	view := m.View()
	for _, v := range []string{"RECEIVE", "TRANSMIT", "1.00 Mbps", "20 pps", "shared scale"} {
		if !strings.Contains(view, v) {
			t.Fatalf("missing %s", v)
		}
	}
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")})
	if !strings.Contains(m.View(), "Packet rate") {
		t.Fatal("units not changed")
	}
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t")})
	if palettes[m.theme].name != "dracula" {
		t.Fatal("theme not changed")
	}
	for _, size := range [][2]int{{38, 12}, {60, 18}, {100, 30}, {180, 50}} {
		m.width, m.height = size[0], size[1]
		if lipgloss.Width(m.View()) > size[0] || lipgloss.Height(m.View()) != size[1] {
			t.Fatal("layout overflow")
		}
	}
}
func TestDashboardIncomplete(t *testing.T) {
	m := demoApp(110, 30)
	m.s.demo = false
	m.s.inv.Rules = nil
	m.s.inv.Chains = nil
	m.s.inv.Warnings = []string{"nft: Operation not permitted"}
	v := m.View()
	if !strings.Contains(v, "Permission denied") || !strings.Contains(v, "— rules") || strings.Contains(v, "0 rules") {
		t.Fatal("misleading coverage display")
	}
}
