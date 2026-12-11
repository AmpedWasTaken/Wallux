package tui

import (
	"strings"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/host"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestMeterGlyphs(t *testing.T) {
	rows, ok := meterDigits("263.8")
	if !ok {
		t.Fatal("missing digits")
	}
	for _, row := range rows {
		if lipgloss.Width(row) != 19 {
			t.Fatal("digit width")
		}
	}
	if _, ok = meterDigits("Inf"); ok {
		t.Fatal("unexpected glyph")
	}
}
func TestFocusAndHero(t *testing.T) {
	m := demoApp(115, 34)
	m.setTab(3)
	m.s.rates = []host.Rate{{Name: "demo0", RxBPS: 1000000, TxBPS: 100000, RxPPS: 20, TxPPS: 10, Valid: true}}
	if !strings.Contains(m.View(), "█") {
		t.Fatal("large meters missing")
	}
	m.key(tea.KeyMsg{Type: tea.KeyF4})
	if !m.focusMode || m.layout().sidebar != 0 || m.layout().main != 115 || strings.Contains(m.View(), "WORKBENCH") {
		t.Fatal("focus did not hide sidebars")
	}
	m.mouse(tea.MouseMsg{X: 3, Y: m.height - 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.focusMode {
		t.Fatal("focus button did not exit")
	}
	for _, size := range [][2]int{{38, 12}, {80, 24}, {120, 30}, {180, 50}} {
		m.width, m.height = size[0], size[1]
		m.focusMode = true
		for tab := 0; tab < len(tabs); tab++ {
			m.setTab(tab)
			v := m.View()
			if lipgloss.Width(v) > size[0] || lipgloss.Height(v) != size[1] {
				t.Fatalf("overflow %v tab %d", size, tab)
			}
		}
	}
	if palettes[themeIndex("transparent")].name != "transparent" {
		t.Fatal("theme missing")
	}
}
func TestCompactMeterFallback(t *testing.T) {
	m := demoApp(60, 18)
	r := host.Rate{Valid: true, RxBPS: 1000000, TxBPS: 1000}
	rows := m.meterRows(r, m.layout())
	if len(rows) != 2 || !strings.Contains(rows[0].text, "1.00 Mbps") {
		t.Fatal("compact metric missing")
	}
}
